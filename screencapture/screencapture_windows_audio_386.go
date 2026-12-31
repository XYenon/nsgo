//go:build windows && 386 && !nsgotui && !nsgoandroidhost

package screencapture

func platformAudioSupported() bool { return false }

func startWinSystemAudio(opts PickOptions, _ func(AudioFrame), _ <-chan struct{}) <-chan struct{} {
	if opts.OnAudioError != nil {
		opts.OnAudioError(ErrUnsupported)
	}
	done := make(chan struct{})
	close(done)
	return done
}
