package mx.supercreate.lanzadera;

import java.io.*;
import java.lang.instrument.Instrumentation;
import java.lang.reflect.Method;
import java.net.*;
import java.nio.charset.StandardCharsets;
import java.nio.file.*;
import java.security.MessageDigest;
import java.time.LocalDateTime;
import java.util.*;
import java.util.regex.*;
import java.util.stream.*;

/** Lanzadera: estable. Baja cliente.json y el núcleo, y le pasa la sincronización. Nunca debe tumbar el juego. */
public final class Lanzadera {
    static final String MANIFIESTO = "https://raw.githubusercontent.com/Jose-5011/supercreate-pack/main/cliente.json";
    static Path datos;

    public static void premain(String args, Instrumentation inst) {
        try {
            run();
        } catch (Throwable t) { // una excepción aquí mataría el juego
            log("ERROR: " + t);
        }
    }

    static void run() throws Exception {
        Path gameDir = gameDir();
        datos = gameDir.resolve(".supercreate");
        Files.createDirectories(datos);
        String url = System.getProperty("supercreate.manifiesto", MANIFIESTO);
        String json = null;
        try {
            json = new String(leer(url), StandardCharsets.UTF_8);
            if (!json.contains("\"files\"")) throw new IOException("manifiesto sin files");
            if (!Boolean.getBoolean("supercreate.soloRevisar")) Files.writeString(datos.resolve("cliente.json"), json);
        } catch (Exception e) { // sin red: se usa el último bueno
            log("No se pudo bajar el manifiesto (" + e + "); se usa el caché");
            json = null;
            Path cache = datos.resolve("cliente.json");
            if (Files.exists(cache)) json = Files.readString(cache);
        }
        if (json == null) { log("Sin manifiesto ni caché; el juego sigue sin actualizar"); return; }

        if (Boolean.getBoolean("supercreate.soloRevisar")) { soloRevisar(gameDir, json); return; }

        Path nucleo = nucleo(json);
        if (nucleo == null) { log("Sin núcleo disponible; el juego sigue sin actualizar"); return; }
        ClassLoader cl = new URLClassLoader(new URL[]{nucleo.toUri().toURL()}, ClassLoader.getSystemClassLoader());
        Method m = cl.loadClass("mx.supercreate.actualizador.Nucleo").getMethod("sincronizar", Path.class, String.class);
        try {
            m.invoke(null, gameDir, json);
        } catch (java.lang.reflect.InvocationTargetException e) {
            throw e.getCause() instanceof Exception x ? x : e;
        }
    }

    /** --gameDir de la línea de comando de Java; si no viene, el directorio actual. */
    static Path gameDir() {
        String cmd = System.getProperty("sun.java.command", "");
        Matcher m = Pattern.compile("--gameDir (.+?)(?= --|$)").matcher(cmd);
        return Path.of(m.find() ? m.group(1).trim() : System.getProperty("user.dir")).toAbsolutePath();
    }

    /** Devuelve el jar del núcleo que toca usar (el del manifiesto, o uno viejo si no se pudo bajar). */
    static Path nucleo(String json) throws Exception {
        Matcher n = Pattern.compile("\"nucleo\"\\s*:\\s*\\{([^}]*)\\}").matcher(json);
        if (n.find()) {
            String v = campo(n.group(1), "version"), u = campo(n.group(1), "url"), sha = campo(n.group(1), "sha256");
            if (v != null && u != null && sha != null && v.matches("[\\w.+-]+")) {
                Path jar = datos.resolve("nucleo-" + v + ".jar");
                try {
                    if (!Files.exists(jar) || !sha(jar, "SHA-256").equalsIgnoreCase(sha)) {
                        log("Bajando núcleo " + v);
                        Path part = datos.resolve("nucleo-" + v + ".jar.part");
                        Files.write(part, leer(u));
                        if (!sha(part, "SHA-256").equalsIgnoreCase(sha)) { Files.delete(part); throw new IOException("sha256 del núcleo distinto"); }
                        Files.move(part, jar, StandardCopyOption.REPLACE_EXISTING);
                    }
                    try (Stream<Path> s = Files.list(datos)) { // fuera los núcleos viejos
                        for (Path p : s.filter(p -> p.getFileName().toString().matches("nucleo-.*\\.jar") && !p.equals(jar)).toList()) Files.deleteIfExists(p);
                    }
                    return jar;
                } catch (Exception e) {
                    log("No se pudo preparar el núcleo " + v + ": " + e);
                }
            }
        }
        try (Stream<Path> s = Files.list(datos)) { // plan B: el núcleo más reciente que haya en disco
            return s.filter(p -> p.getFileName().toString().matches("nucleo-.*\\.jar"))
                    .max(Comparator.comparingLong(p -> p.toFile().lastModified())).orElse(null);
        }
    }

    /** Dice cuántos archivos bajaría, sin bajar nada. */
    static void soloRevisar(Path gameDir, String json) throws Exception {
        int total = 0, faltan = 0;
        Matcher o = Pattern.compile("\\{[^{}]*\"path\"[^{}]*\\}").matcher(json);
        while (o.find()) {
            String path = campo(o.group(), "path"), algo = campo(o.group(), "algo"), hash = campo(o.group(), "hash");
            if (path == null || !path.matches("(mods|resourcepacks|shaderpacks)/(?!\\.\\.?$)[^/\\\\]+")) continue;
            total++;
            Path f = gameDir.resolve(path);
            if (!Files.exists(f) || !sha(f, algo.replaceFirst("(?i)sha", "SHA-")).equalsIgnoreCase(hash)) faltan++;
        }
        String r = "soloRevisar: pack " + campo(json, "version") + ", " + total + " archivos, se bajarían " + faltan
                + ", núcleo " + (json.contains("\"nucleo\"") ? "declarado" : "NO declarado");
        log(r);
        System.out.println(r);
    }

    static String campo(String s, String k) {
        Matcher m = Pattern.compile("\"" + k + "\"\\s*:\\s*\"([^\"]*)\"").matcher(s);
        return m.find() ? m.group(1) : null;
    }

    static byte[] leer(String url) throws IOException {
        URLConnection c = URI.create(url).toURL().openConnection();
        c.setConnectTimeout(10_000);
        c.setReadTimeout(10_000);
        c.setRequestProperty("User-Agent", "SuperCreate-actualizador");
        try (InputStream in = c.getInputStream()) { return in.readAllBytes(); }
    }

    static String sha(Path p, String algo) throws Exception {
        MessageDigest md = MessageDigest.getInstance(algo);
        try (InputStream in = Files.newInputStream(p)) {
            byte[] b = new byte[65536];
            for (int n; (n = in.read(b)) > 0; ) md.update(b, 0, n);
        }
        return HexFormat.of().formatHex(md.digest());
    }

    static void log(String s) {
        try {
            if (datos != null) Files.writeString(datos.resolve("actualizador.log"), LocalDateTime.now() + " [lanzadera] " + s + "\n",
                    StandardCharsets.UTF_8, StandardOpenOption.CREATE, StandardOpenOption.APPEND);
        } catch (Exception ignorado) { }
    }
}
