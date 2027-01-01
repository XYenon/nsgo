// nsgo-fs.js keeps the files of Go's os on the web, in the origin private
// file system under its directory "fs", through sync access handles. Loaded
// before wasm_exec.js, it puts in globalThis.fs, whose calls are the ones of
// Node's fs that Go's syscall makes. A worker, such as the one web.StartWorker
// starts, answers them itself. The page cannot hold such a handle: its calls
// go to this script started as the worker named "nsgo-fs" at the first call.
// Calls are answered one at a time, in the order they came. A globalThis.fs
// that is there already stays, and a browser without the origin private file
// system keeps wasm_exec.js's stand-in, which fails every call but the writes
// to fds 1 and 2.
"use strict";

if (typeof WorkerGlobalScope === "undefined" || !(self instanceof WorkerGlobalScope)) {
  const url = document.currentScript?.src;
  if (url && typeof Worker === "function") installFS(fsWorker(url));
} else if (self.name === "nsgo-fs") {
  const run = fsOps();
  self.onmessage = (e) => {
    const { id, op, args } = e.data;
    run(op, args).then(
      (result) => self.postMessage({ id, result }, result instanceof Uint8Array ? [result.buffer] : []),
      (err) => self.postMessage({ id, error: { code: err.code, message: err.message } }),
    );
  };
} else {
  const run = fsOps();
  installFS((op, args, done) =>
    run(op, args).then(
      (result) => done(null, result),
      (err) => done(err),
    ),
  );
}

// fsWorker gives the call of installFS that sends each call to the worker of
// url.
function fsWorker(url) {
  let worker = null;
  let next = 0;
  const waiting = new Map();
  const failure = (e) => Object.assign(new Error(e.message), { code: e.code });
  return (op, args, done, transfer) => {
    if (!worker) {
      worker = new Worker(url, { name: "nsgo-fs" });
      worker.onmessage = (e) => {
        const cb = waiting.get(e.data.id);
        waiting.delete(e.data.id);
        if (e.data.error) cb(failure(e.data.error));
        else cb(null, e.data.result);
      };
      worker.onerror = (e) => {
        const err = failure({ code: "EIO", message: "nsgo-fs.js: " + (e.message || "the worker failed") });
        for (const cb of waiting.values()) cb(err);
        waiting.clear();
      };
    }
    const id = ++next;
    waiting.set(id, done);
    worker.postMessage({ id, op, args }, transfer ?? []);
  };
}

// installFS puts in globalThis.fs, which makes each call by call(op, args,
// done, transfer).
function installFS(call) {
  if (globalThis.fs || !globalThis.navigator?.storage?.getDirectory) return;
  const failure = (e) => Object.assign(new Error(e.message), { code: e.code });
  const enosys = (done) => done(failure({ code: "ENOSYS", message: "not implemented" }));
  const only = (done) => (err) => done(err);
  // stats gives a worker's stat the isDirectory of Node's Stats, which Go calls.
  const stats = (done) => (err, st) =>
    done(err, st && Object.assign(st, { isDirectory: () => (st.mode & 0o170000) === 0o040000 }));
  const decoder = new TextDecoder("utf-8");
  let outputBuf = "";
  globalThis.fs = {
    nsgo: true,
    // Node's values, from which Go makes the flags of open.
    constants: { O_WRONLY: 1, O_RDWR: 2, O_CREAT: 64, O_TRUNC: 512, O_APPEND: 1024, O_EXCL: 128, O_DIRECTORY: 65536 },
    // writeSync writes the runtime's fds 1 and 2 to the console, as wasm_exec.js's does.
    writeSync(fd, buf) {
      outputBuf += decoder.decode(buf);
      const nl = outputBuf.lastIndexOf("\n");
      if (nl !== -1) {
        console.log(outputBuf.substring(0, nl));
        outputBuf = outputBuf.substring(nl + 1);
      }
      return buf.length;
    },
    write(fd, buf, offset, length, position, done) {
      if (fd === 1 || fd === 2) {
        if (offset !== 0 || length !== buf.length || position !== null) return enosys(done);
        done(null, this.writeSync(fd, buf));
        return;
      }
      const data = buf.slice(offset, offset + length);
      call("write", [fd, data, position], done, [data.buffer]);
    },
    read(fd, buf, offset, length, position, done) {
      call("read", [fd, length, position], (err, data) => {
        if (err) return done(err);
        buf.set(data, offset);
        done(null, data.length);
      });
    },
    open: (path, flags, mode, done) => call("open", [path, flags], done),
    close: (fd, done) => call("close", [fd], only(done)),
    fstat: (fd, done) => call("fstat", [fd], stats(done)),
    stat: (path, done) => call("stat", [path], stats(done)),
    lstat: (path, done) => call("lstat", [path], stats(done)),
    fsync: (fd, done) => call("fsync", [fd], only(done)),
    ftruncate: (fd, length, done) => call("ftruncate", [fd, length], only(done)),
    truncate: (path, length, done) => call("truncate", [path, length], only(done)),
    mkdir: (path, perm, done) => call("mkdir", [path], only(done)),
    readdir: (path, done) => call("readdir", [path], done),
    unlink: (path, done) => call("unlink", [path], only(done)),
    rmdir: (path, done) => call("rmdir", [path], only(done)),
    rename: (from, to, done) => call("rename", [from, to], only(done)),
    utimes: (path, atime, mtime, done) => call("utimes", [path], only(done)),
    // Files have no owners or modes to change: these succeed and keep them.
    chmod: (path, mode, done) => done(null),
    fchmod: (fd, mode, done) => done(null),
    chown: (path, uid, gid, done) => done(null),
    fchown: (fd, uid, gid, done) => done(null),
    lchown: (path, uid, gid, done) => done(null),
    link: (path, link, done) => enosys(done),
    symlink: (path, link, done) => enosys(done),
    readlink: (path, done) => enosys(done),
  };
}

// fsOps gives run(op, args), which makes one call of Node's fs after the
// ones before it and gives its result, or fails with an error of the code
// Go expects.
function fsOps() {
  const ENOENT = "ENOENT", EEXIST = "EEXIST", ENOTDIR = "ENOTDIR", EISDIR = "EISDIR";
  const ENOTEMPTY = "ENOTEMPTY", EBADF = "EBADF", EBUSY = "EBUSY", EINVAL = "EINVAL";
  const S_IFDIR = 0o040000, S_IFREG = 0o100000;
  // Node's values of the flags that Go passes, as globalThis.fs.constants gives them.
  const O_WRONLY = 1, O_RDWR = 2, O_CREAT = 64, O_EXCL = 128, O_TRUNC = 512, O_APPEND = 1024, O_DIRECTORY = 65536;

  class FSError extends Error {
    constructor(code, message) {
      super(message ? code + ": " + message : code);
      this.code = code;
    }
  }

  // fail turns what the file system API throws into the error Go expects.
  const fail = (err, path) => {
    if (err instanceof FSError) return err;
    switch (err?.name) {
      case "NotFoundError":
        return new FSError(ENOENT, path);
      case "TypeMismatchError":
        return new FSError(ENOTDIR, path);
      case "NoModificationAllowedError":
        return new FSError(EBUSY, path);
      case "InvalidModificationError":
        return new FSError(ENOTEMPTY, path);
      case "QuotaExceededError":
        return new FSError("ENOSPC", path);
    }
    return new FSError("EIO", String(err?.message ?? err));
  };

  let rootPromise = null;
  const root = () => (rootPromise ??= navigator.storage.getDirectory().then((r) => r.getDirectoryHandle("fs", { create: true })));

  // split gives the names of an absolute path, "." and ".." resolved.
  const split = (path) => {
    if (typeof path !== "string" || !path.startsWith("/")) throw new FSError(EINVAL, String(path));
    const names = [];
    for (const n of path.split("/")) {
      if (n === "" || n === ".") continue;
      if (n === "..") names.pop();
      else names.push(n);
    }
    return names;
  };

  // dirOf finds the directory of names, through the handles it found
  // before, each a quarter of a millisecond less: a handle names a path, and
  // stays good for the directory that another context removes and makes
  // again there.
  const dirs = new Map(); // a directory's path → its handle
  const dirOf = async (names) => {
    let d = await root();
    for (let i = 0; i < names.length; i++) {
      const key = names.slice(0, i + 1).join("/");
      const known = dirs.get(key);
      if (known) {
        d = known;
        continue;
      }
      try {
        d = await d.getDirectoryHandle(names[i]);
        dirs.set(key, d);
      } catch (err) {
        const at = "/" + names.slice(0, i + 1).join("/");
        if (err?.name === "TypeMismatchError") throw new FSError(ENOTDIR, at);
        throw fail(err, at);
      }
    }
    return d;
  };

  // entry finds what path names: a directory or a file handle, or null.
  const entry = async (path) => {
    const names = split(path);
    if (names.length === 0) return { kind: "directory", handle: await root(), names };
    const parent = await dirOf(names.slice(0, -1));
    const name = names[names.length - 1];
    try {
      return { kind: "file", handle: await parent.getFileHandle(name), parent, name, names };
    } catch (err) {
      if (err?.name !== "TypeMismatchError" && err?.name !== "NotFoundError") throw fail(err, path);
    }
    try {
      return { kind: "directory", handle: await parent.getDirectoryHandle(name), parent, name, names };
    } catch (err) {
      if (err?.name === "NotFoundError") return null;
      throw fail(err, path);
    }
  };

  // Open files share one sync access handle a path, as a file takes only one.
  const files = new Map(); // path → {fh, sah, refs, mtime}
  const fds = new Map(); // fd → {path, file, dir, pos, append, write}
  let nextFD = 3, nextIno = 1;
  const inos = new Map();
  const ino = (path) => {
    let n = inos.get(path);
    if (!n) inos.set(path, (n = nextIno++));
    return n;
  };

  const canonical = (path) => "/" + split(path).join("/");

  const stat = async (path) => {
    path = canonical(path);
    const open = files.get(path);
    if (open) return statOf(path, false, open.sah.getSize(), open.mtime);
    const e = await entry(path);
    if (!e) throw new FSError(ENOENT, path);
    if (e.kind === "directory") return statOf(path, true, 0, 0);
    const f = await e.handle.getFile();
    return statOf(path, false, f.size, f.lastModified);
  };

  const statOf = (path, dir, size, mtime) => ({
    dev: 1, ino: ino(path), mode: dir ? S_IFDIR | 0o755 : S_IFREG | 0o644, nlink: 1, uid: 0, gid: 0, rdev: 0,
    size, blksize: 4096, blocks: Math.ceil(size / 512), atimeMs: mtime, mtimeMs: mtime, ctimeMs: mtime,
  });

  const fdOf = (fd) => {
    const f = fds.get(fd);
    if (!f) throw new FSError(EBADF, String(fd));
    return f;
  };

  const ops = {
    async open(path, flags) {
      path = canonical(path);
      const names = split(path);
      let e = await entry(path);
      if (e && flags & O_CREAT && flags & O_EXCL) throw new FSError(EEXIST, path);
      if (e?.kind === "directory") {
        if (flags & (O_WRONLY | O_RDWR)) throw new FSError(EISDIR, path);
        const fd = nextFD++;
        fds.set(fd, { path, dir: true });
        return fd;
      }
      if (flags & O_DIRECTORY) throw new FSError(e ? ENOTDIR : ENOENT, path);
      let open = files.get(path);
      if (!open) {
        if (!e) {
          if (!(flags & O_CREAT)) throw new FSError(ENOENT, path);
          const parent = await dirOf(names.slice(0, -1));
          try {
            e = { handle: await parent.getFileHandle(names[names.length - 1], { create: true }) };
          } catch (err) {
            throw fail(err, path);
          }
        }
        let sah;
        try {
          sah = await e.handle.createSyncAccessHandle();
        } catch (err) {
          throw fail(err, path);
        }
        open = { fh: e.handle, sah, refs: 0, mtime: Date.now() };
        files.set(path, open);
      }
      open.refs++;
      const write = (flags & (O_WRONLY | O_RDWR)) !== 0;
      if (flags & O_TRUNC && write) {
        open.sah.truncate(0);
        open.mtime = Date.now();
      }
      const fd = nextFD++;
      fds.set(fd, { path, file: open, pos: 0, append: (flags & O_APPEND) !== 0, write });
      return fd;
    },
    close(fd) {
      const f = fdOf(fd);
      fds.delete(fd);
      if (f.file && --f.file.refs === 0) {
        f.file.sah.flush();
        f.file.sah.close();
        files.delete(f.path);
      }
      return null;
    },
    read(fd, length, position) {
      const f = fdOf(fd);
      if (f.dir) throw new FSError(EISDIR, f.path);
      const buf = new Uint8Array(length);
      const at = position ?? f.pos;
      const n = f.file.sah.read(buf, { at });
      if (position == null) f.pos = at + n;
      return buf.subarray(0, n);
    },
    write(fd, data, position) {
      const f = fdOf(fd);
      if (f.dir) throw new FSError(EISDIR, f.path);
      if (!f.write) throw new FSError(EBADF, f.path);
      const at = f.append ? f.file.sah.getSize() : position ?? f.pos;
      const n = f.file.sah.write(data, { at });
      if (position == null || f.append) f.pos = at + n;
      f.file.mtime = Date.now();
      return n;
    },
    fstat(fd) {
      const f = fdOf(fd);
      if (f.dir) return statOf(f.path, true, 0, 0);
      return statOf(f.path, false, f.file.sah.getSize(), f.file.mtime);
    },
    stat,
    lstat: stat,
    fsync(fd) {
      const f = fdOf(fd);
      if (f.file) f.file.sah.flush();
      return null;
    },
    ftruncate(fd, length) {
      const f = fdOf(fd);
      if (f.dir) throw new FSError(EISDIR, f.path);
      f.file.sah.truncate(length);
      f.file.mtime = Date.now();
      return null;
    },
    async truncate(path, length) {
      const fd = await ops.open(path, O_WRONLY);
      try {
        return ops.ftruncate(fd, length);
      } finally {
        ops.close(fd);
      }
    },
    async mkdir(path) {
      path = canonical(path);
      const names = split(path);
      if (names.length === 0 || (await entry(path))) throw new FSError(EEXIST, path);
      const parent = await dirOf(names.slice(0, -1));
      try {
        await parent.getDirectoryHandle(names[names.length - 1], { create: true });
      } catch (err) {
        throw fail(err, path);
      }
      return null;
    },
    async readdir(path) {
      const names = [];
      const d = await dirOf(split(path));
      for await (const name of d.keys()) names.push(name);
      return names;
    },
    async unlink(path) {
      path = canonical(path);
      const e = await entry(path);
      if (!e) throw new FSError(ENOENT, path);
      if (e.kind === "directory") throw new FSError(EISDIR, path);
      if (files.has(path)) throw new FSError(EBUSY, path);
      try {
        await e.parent.removeEntry(e.name);
      } catch (err) {
        throw fail(err, path);
      }
      inos.delete(path);
      return null;
    },
    async rmdir(path) {
      path = canonical(path);
      const e = await entry(path);
      if (!e) throw new FSError(ENOENT, path);
      if (e.kind !== "directory") throw new FSError(ENOTDIR, path);
      if (!e.parent) throw new FSError(EBUSY, path);
      try {
        await e.parent.removeEntry(e.name);
      } catch (err) {
        throw fail(err, path);
      }
      return null;
    },
    async rename(from, to) {
      from = canonical(from);
      to = canonical(to);
      if (from === to) return null;
      const src = await entry(from);
      if (!src || !src.parent) throw new FSError(ENOENT, from);
      if (files.has(from) || files.has(to)) throw new FSError(EBUSY, from);
      const names = split(to);
      const destDir = await dirOf(names.slice(0, -1));
      const name = names[names.length - 1];
      const dest = await entry(to);
      if (dest) {
        if (dest.kind !== src.kind) throw new FSError(dest.kind === "directory" ? EISDIR : ENOTDIR, to);
        try {
          await destDir.removeEntry(name);
        } catch (err) {
          throw fail(err, to);
        }
      }
      if (src.kind === "directory" && (to + "/").startsWith(from + "/")) throw new FSError(EINVAL, to);
      if (typeof src.handle.move === "function") {
        try {
          await src.handle.move(destDir, name);
          return null;
        } catch (err) {
          if (err?.name !== "NotSupportedError") throw fail(err, from);
        }
      }
      await copy(src, destDir, name);
      await src.parent.removeEntry(src.name, { recursive: true });
      return null;
    },
    utimes() {
      return null;
    },
  };

  // copy copies src into dir as name, for a browser whose handles cannot move.
  const copy = async (src, dir, name) => {
    if (src.kind === "file") {
      const data = new Uint8Array(await (await src.handle.getFile()).arrayBuffer());
      const sah = await (await dir.getFileHandle(name, { create: true })).createSyncAccessHandle();
      try {
        sah.truncate(0);
        sah.write(data, { at: 0 });
        sah.flush();
      } finally {
        sah.close();
      }
      return;
    }
    const sub = await dir.getDirectoryHandle(name, { create: true });
    for await (const [child, handle] of src.handle.entries()) {
      await copy({ kind: handle.kind, handle }, sub, child);
    }
  };

  let queue = Promise.resolve();
  return (op, args) => {
    const done = queue.then(async () => {
      const run = ops[op];
      try {
        if (!run) throw new FSError("ENOSYS", op);
        return await run(...args);
      } catch (err) {
        throw fail(err, op);
      }
    });
    queue = done.catch(() => {});
    return done;
  };
}
