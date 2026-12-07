import java.io.File;
import java.util.Arrays;

/** Juego de mentiras: solo avisa que arrancó y lista mods/. */
public class Falso {
    public static void main(String[] a) {
        System.out.println("JUEGO ARRANCÓ");
        String dir = a.length > 1 ? a[1] : ".";
        String[] mods = new File(dir, "mods").list();
        if (mods != null) Arrays.sort(mods);
        System.out.println("MODS: " + (mods == null ? "" : String.join(" ", mods)));
    }
}
