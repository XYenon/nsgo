package android.content;
public class Intent {
    public static final int FLAG_ACTIVITY_SINGLE_TOP = 1;
    public static final int FLAG_ACTIVITY_REORDER_TO_FRONT = 2;
    private String action;
    public Intent() {}
    public Intent(String action) { this.action = action; }
    public Intent(Context c, Class<?> type) {}
    public String getAction() { return action; }
    public Intent setPackage(String pkg) { return this; }
    public Intent addFlags(int flags) { return this; }
    public Intent putExtra(String name, String value) { return this; }
    public Intent putExtra(String name, boolean value) { return this; }
    public String getStringExtra(String name) { return null; }
}
