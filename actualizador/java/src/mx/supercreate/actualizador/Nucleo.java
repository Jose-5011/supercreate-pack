package mx.supercreate.actualizador;

import java.awt.*;
import java.io.*;
import java.net.URI;
import java.net.http.*;
import java.nio.charset.StandardCharsets;
import java.nio.file.*;
import java.security.MessageDigest;
import java.time.Duration;
import java.time.LocalDateTime;
import java.util.*;
import java.util.List;
import java.util.concurrent.*;
import java.util.concurrent.atomic.AtomicInteger;
import java.util.regex.*;
import javax.swing.*;
import javax.swing.border.*;
import javax.swing.plaf.basic.BasicProgressBarUI;

/** Núcleo: sincroniza mods/resourcepacks/shaderpacks con cliente.json (misma lógica que actualizar.ps1) y muestra el progreso. */
public final class Nucleo {
    static final Pattern RUTA = Pattern.compile("(mods|resourcepacks|shaderpacks)/(?!\\.\\.?$)[^/\\\\]+");
    static final String ESTADO = ".supercreate-actualizador.json";
    static final HttpClient HTTP = HttpClient.newBuilder().followRedirects(HttpClient.Redirect.ALWAYS).connectTimeout(Duration.ofSeconds(15)).build();
    static Path log;

    /** Lo invoca la lanzadera por reflexión. No lanza nada: el juego debe arrancar pase lo que pase. */
    public static void sincronizar(Path gameDir, String manifiesto) {
        try {
            log = gameDir.resolve(".supercreate/actualizador.log");
            Files.createDirectories(log.getParent());
            run(gameDir, manifiesto);
        } catch (Throwable t) {
            log("ERROR: " + t);
        }
    }

    static void run(Path dir, String manifiesto) throws Exception {
        @SuppressWarnings("unchecked") Map<String, Object> pack = (Map<String, Object>) Json.parse(manifiesto);
        String version = (String) pack.get("version");
        Ventana v = new Ventana();
        v.poner("Revisando el pack " + version + "…", 0, false);

        // Aviso si el perfil no tiene el NeoForge que pide el pack
        String aviso = null;
        Matcher nf = Pattern.compile("--fml\\.neoForgeVersion (\\S+)").matcher(System.getProperty("sun.java.command", ""));
        if (nf.find() && !nf.group(1).equals(pack.get("neoforge"))) {
            aviso = "Este perfil tiene NeoForge " + nf.group(1) + "; el pack pide " + pack.get("neoforge") + ". Vuelve a correr el instalador.";
            log(aviso);
        }

        Map<String, Map<String, String>> quiero = new LinkedHashMap<>();
        for (Object o : (List<?>) pack.get("files")) {
            @SuppressWarnings("unchecked") Map<String, String> f = (Map<String, String>) o;
            if (RUTA.matcher(f.get("path")).matches()) quiero.put(f.get("path"), f); // nunca escribir fuera de esas carpetas
        }

        Path estado = dir.resolve(ESTADO);
        List<String> viejos = null; // null = primera vez
        if (Files.exists(estado)) {
            viejos = new ArrayList<>();
            Object fs = ((Map<?, ?>) Json.parse(Files.readString(estado))).get("files");
            if (fs instanceof List<?> l) for (Object x : l) viejos.add((String) x);
            else if (fs instanceof String s) viejos.add(s);
        }

        List<Map<String, String>> pendientes = new ArrayList<>();
        for (Map<String, String> f : quiero.values()) {
            Path dst = dir.resolve(f.get("path"));
            if (!Files.exists(dst) || !hash(dst, f.get("algo")).equalsIgnoreCase(f.get("hash"))) pendientes.add(f);
        }

        int quitados = 0;
        if (viejos != null) { // quitar solo lo que nosotros instalamos y ya no está en el pack
            for (String p : viejos)
                if (!quiero.containsKey(p) && RUTA.matcher(p).matches() && Files.deleteIfExists(dir.resolve(p))) { log("quitado " + p); quitados++; }
        } else { // primera vez: jars ajenos se apartan (no se borran) por si chocan con los del pack
            Path mods = dir.resolve("mods");
            if (Files.isDirectory(mods)) {
                List<Path> ajenos;
                try (var s = Files.list(mods)) {
                    ajenos = s.filter(p -> p.toString().endsWith(".jar") && !quiero.containsKey("mods/" + p.getFileName())).toList();
                }
                if (!ajenos.isEmpty()) {
                    v.poner("Apartando " + ajenos.size() + " mod(s) que no son del pack…", 0, true);
                    Path aparte = Files.createDirectories(mods.resolve("_desactivados_supercreate"));
                    for (Path p : ajenos) {
                        Files.move(p, aparte.resolve(p.getFileName()), StandardCopyOption.REPLACE_EXISTING);
                        log("apartado " + p.getFileName() + " -> mods/_desactivados_supercreate/");
                        quitados++;
                    }
                }
            }
        }

        // Descargas: 4 en paralelo; un fallo no aborta los demás
        int total = pendientes.size(), nuevos = 0;
        List<String> fallos = Collections.synchronizedList(new ArrayList<>());
        if (total > 0) {
            AtomicInteger iniciadas = new AtomicInteger(), hechas = new AtomicInteger(), buenas = new AtomicInteger();
            ExecutorService pool = Executors.newFixedThreadPool(4, r -> { Thread t = new Thread(r, "supercreate-bajada"); t.setDaemon(true); return t; });
            List<Future<?>> fs = new ArrayList<>();
            for (Map<String, String> f : pendientes) fs.add(pool.submit(() -> {
                int k = iniciadas.incrementAndGet();
                String path = f.get("path");
                v.poner("Bajando " + k + " de " + total + ": " + nombreCorto(path) + "…", hechas.get() * 100 / total, true);
                try {
                    Path dst = dir.resolve(path);
                    Files.createDirectories(dst.getParent());
                    bajar(f.get("url"), dst, f.get("algo"), f.get("hash"));
                    log("bajado " + path);
                    buenas.incrementAndGet();
                } catch (Exception e) {
                    fallos.add(path);
                    log("FALLÓ " + path + ": " + e);
                }
                v.poner("Bajando " + k + " de " + total + "…", hechas.incrementAndGet() * 100 / total, true);
            }));
            for (Future<?> f : fs) f.get();
            pool.shutdown();
            nuevos = buenas.get();
        }

        // Guardar qué instalamos (solo lo que de verdad quedó en disco)
        StringBuilder sb = new StringBuilder("{\"version\":\"" + esc(version) + "\",\"files\":[");
        String sep = "";
        for (String p : new TreeSet<>(quiero.keySet())) if (Files.exists(dir.resolve(p))) { sb.append(sep).append('"').append(esc(p)).append('"'); sep = ","; }
        Files.writeString(estado, sb.append("]}").toString());

        log("Pack " + version + ": " + nuevos + " nuevos, " + quitados + " quitados, " + fallos.size() + " fallos");
        if (nuevos + quitados > 0) v.mostrar("Listo: " + nuevos + " nuevos, " + quitados + " quitados", 1500);
        if (aviso != null) v.mostrar(aviso, 3000);
        if (!fallos.isEmpty()) v.mostrar(fallos.size() + " archivos no se pudieron bajar; se usará lo que ya tenías", 3000);
        v.cerrar();
    }

    static String nombreCorto(String path) {
        String n = path.substring(path.indexOf('/') + 1).replaceFirst("\\.[^.]+$", "");
        String corto = n.replaceFirst("[-_+ ]v?\\d.*$", "");
        return corto.isEmpty() ? n : corto;
    }

    static void bajar(String url, Path dst, String algo, String hash) throws Exception {
        Path part = dst.resolveSibling(dst.getFileName() + ".part");
        try {
            MessageDigest md = MessageDigest.getInstance(algoJava(algo));
            try (InputStream in = abrir(url); OutputStream out = Files.newOutputStream(part)) {
                byte[] b = new byte[65536];
                for (int n; (n = in.read(b)) > 0; ) { md.update(b, 0, n); out.write(b, 0, n); }
            }
            if (!HexFormat.of().formatHex(md.digest()).equalsIgnoreCase(hash)) throw new IOException("hash distinto");
            Files.move(part, dst, StandardCopyOption.REPLACE_EXISTING);
        } finally {
            Files.deleteIfExists(part);
        }
    }

    static InputStream abrir(String url) throws Exception {
        if (url.startsWith("file:")) return Files.newInputStream(Path.of(URI.create(url))); // para pruebas
        HttpResponse<InputStream> r = HTTP.send(HttpRequest.newBuilder(URI.create(url)).header("User-Agent", "SuperCreate-actualizador")
                .timeout(Duration.ofMinutes(10)).build(), HttpResponse.BodyHandlers.ofInputStream());
        if (r.statusCode() != 200) throw new IOException("HTTP " + r.statusCode());
        return r.body();
    }

    static String algoJava(String a) { return a.replaceFirst("(?i)sha", "SHA-"); }

    static String hash(Path p, String algo) throws Exception {
        MessageDigest md = MessageDigest.getInstance(algoJava(algo));
        try (InputStream in = Files.newInputStream(p)) {
            byte[] b = new byte[65536];
            for (int n; (n = in.read(b)) > 0; ) md.update(b, 0, n);
        }
        return HexFormat.of().formatHex(md.digest());
    }

    static String esc(String s) { return s.replace("\\", "\\\\").replace("\"", "\\\""); }

    static synchronized void log(String s) {
        try {
            Files.writeString(log, LocalDateTime.now() + " [nucleo] " + s + "\n", StandardCharsets.UTF_8, StandardOpenOption.CREATE, StandardOpenOption.APPEND);
        } catch (Exception ignorado) { }
    }

    /** Ventana de progreso. En Mac (AWT antes de GLFW rompe Minecraft) o sin pantalla no existe: solo log. Aparece si hay trabajo o pasa 1 s. */
    static final class Ventana {
        final boolean activa = !GraphicsEnvironment.isHeadless() && !System.getProperty("os.name", "").toLowerCase().contains("mac");
        final long t0 = System.nanoTime();
        volatile boolean mostrada;
        JFrame f; JLabel estado; JProgressBar barra; // solo se tocan en el hilo de Swing

        void poner(String texto, int pct, boolean forzar) {
            if (!activa || (!mostrada && !forzar && System.nanoTime() - t0 < 1_000_000_000L)) return;
            mostrada = true;
            SwingUtilities.invokeLater(() -> {
                try {
                    if (f == null) crear();
                    estado.setText(texto);
                    barra.setValue(pct);
                } catch (Throwable t) { log("ventana: " + t); }
            });
        }

        void mostrar(String texto, int ms) {
            poner(texto, 100, true);
            if (activa) try { Thread.sleep(ms); } catch (InterruptedException e) { Thread.currentThread().interrupt(); }
        }

        void cerrar() {
            if (!mostrada) return;
            try { SwingUtilities.invokeAndWait(() -> { if (f != null) f.dispose(); }); } catch (Throwable t) { log("ventana: " + t); }
        }

        void crear() {
            Color carbon = new Color(0x2B2B2B), texto = new Color(0xEDE6DA), laton = new Color(0xC8963E), verde = new Color(0x9BE15D), cobre = new Color(0xB87333);
            Font base = new JLabel().getFont();
            JLabel titulo = new JLabel("SuperCreate");
            titulo.setForeground(laton);
            titulo.setFont(base.deriveFont(Font.BOLD, 22f));
            estado = new JLabel(" ");
            estado.setForeground(texto);
            estado.setFont(base.deriveFont(Font.PLAIN, 13f));
            barra = new JProgressBar(0, 100);
            barra.setUI(new BasicProgressBarUI());
            barra.setForeground(verde);
            barra.setBackground(new Color(0x3A3A3A));
            barra.setBorderPainted(false);
            barra.setPreferredSize(new Dimension(380, 12));
            JPanel p = new JPanel(new BorderLayout(0, 10));
            p.setBackground(carbon);
            p.setBorder(new CompoundBorder(new LineBorder(cobre, 2), new EmptyBorder(16, 20, 18, 20)));
            p.add(titulo, BorderLayout.NORTH);
            p.add(estado, BorderLayout.CENTER);
            p.add(barra, BorderLayout.SOUTH);
            f = new JFrame("SuperCreate");
            f.setUndecorated(true);
            f.setContentPane(p);
            f.setSize(420, 140);
            f.setLocationRelativeTo(null);
            f.setAlwaysOnTop(true);
            f.setVisible(true);
        }
    }

    /** Parser JSON mínimo: objetos, arreglos, cadenas y literales. Alcanza para cliente.json y el archivo de estado. */
    static final class Json {
        final String s; int i;
        Json(String s) { this.s = s; }
        static Object parse(String s) { return new Json(s).valor(); }

        void ws() { while (i < s.length() && Character.isWhitespace(s.charAt(i))) i++; }

        Object valor() {
            ws();
            char c = s.charAt(i);
            if (c == '{') {
                Map<String, Object> m = new LinkedHashMap<>();
                i++; ws();
                if (s.charAt(i) == '}') { i++; return m; }
                do { ws(); String k = cadena(); ws(); i++; /* : */ m.put(k, valor()); ws(); } while (s.charAt(i++) == ',');
                return m;
            }
            if (c == '[') {
                List<Object> l = new ArrayList<>();
                i++; ws();
                if (s.charAt(i) == ']') { i++; return l; }
                do { l.add(valor()); ws(); } while (s.charAt(i++) == ',');
                return l;
            }
            if (c == '"') return cadena();
            int j = i;
            while (i < s.length() && ",}] \n\r\t".indexOf(s.charAt(i)) < 0) i++;
            String t = s.substring(j, i); // número o true/false/null: no se usan; se dejan como texto
            return t.equals("null") ? null : t;
        }

        String cadena() {
            StringBuilder b = new StringBuilder();
            i++; // "
            for (char c; (c = s.charAt(i++)) != '"'; ) {
                if (c != '\\') { b.append(c); continue; }
                c = s.charAt(i++);
                switch (c) {
                    case 'n' -> b.append('\n');
                    case 't' -> b.append('\t');
                    case 'r' -> b.append('\r');
                    case 'b' -> b.append('\b');
                    case 'f' -> b.append('\f');
                    case 'u' -> { b.append((char) Integer.parseInt(s.substring(i, i + 4), 16)); i += 4; }
                    default -> b.append(c);
                }
            }
            return b.toString();
        }
    }
}
