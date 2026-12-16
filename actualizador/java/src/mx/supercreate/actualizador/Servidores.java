package mx.supercreate.actualizador;

import java.io.*;
import java.nio.file.*;
import java.util.*;

/** Pone el servidor del pack en la lista de Multijugador (servers.dat, NBT sin comprimir) si su IP no está ya.
 *  Lee y reescribe cualquier etiqueta tal cual para no perder nada de la lista del jugador. DataInput usa UTF-8 modificado, igual que NBT. */
final class Servidores {
    private Servidores() { }

    /** Etiqueta NBT: tipo, nombre y valor (Byte, Short, Integer, Long, Float, Double, byte[], String, Lista, List&lt;Etiqueta&gt;, int[], long[]). */
    record Etiqueta(int tipo, String nombre, Object valor) { }
    record Lista(int tipo, List<Object> items) { }

    /** Devuelve true si escribió el archivo. */
    static boolean poner(Path gameDir, String nombre, String ip) throws IOException {
        Path ruta = gameDir.resolve("servers.dat");
        byte[] dat = Files.exists(ruta) ? Files.readAllBytes(ruta) : new byte[0];
        byte[] nuevo = agregar(dat, nombre, ip);
        if (nuevo == null) return false;
        if (dat.length > 0) Files.write(gameDir.resolve("servers.dat.bak-supercreate"), dat);
        Path tmp = gameDir.resolve("servers.dat.tmp-supercreate");
        Files.write(tmp, nuevo);
        Files.move(tmp, ruta, StandardCopyOption.REPLACE_EXISTING, StandardCopyOption.ATOMIC_MOVE);
        return true;
    }

    /** El archivo con el servidor agregado al principio, o null si ya estaba. Lanza IOException si el archivo no es una lista de servidores. */
    @SuppressWarnings("unchecked")
    static byte[] agregar(byte[] dat, String nombre, String ip) throws IOException {
        String nombreRaiz = "";
        List<Etiqueta> raiz = new ArrayList<>();
        if (dat.length > 0) {
            DataInputStream in = new DataInputStream(new ByteArrayInputStream(dat));
            if (in.readUnsignedByte() != 10) throw new IOException("servers.dat no empieza con un compuesto");
            nombreRaiz = in.readUTF();
            raiz = (List<Etiqueta>) leer(in, 10, 0);
        }
        int i = -1;
        for (int k = 0; k < raiz.size(); k++) if (raiz.get(k).nombre().equals("servers")) i = k;
        if (i < 0) { raiz.add(new Etiqueta(9, "servers", new Lista(10, new ArrayList<>()))); i = raiz.size() - 1; }
        if (raiz.get(i).tipo() != 9 || !(raiz.get(i).valor() instanceof Lista l) || (!l.items().isEmpty() && l.tipo() != 10))
            throw new IOException("'servers' no es una lista de servidores");
        for (Object it : l.items())
            for (Etiqueta e : (List<Etiqueta>) it)
                if (e.nombre().equals("ip") && e.valor() instanceof String s && s.strip().equalsIgnoreCase(ip)) return null;
        List<Object> items = new ArrayList<>();
        items.add(new ArrayList<>(List.of(new Etiqueta(8, "name", nombre), new Etiqueta(8, "ip", ip))));
        items.addAll(l.items());
        raiz.set(i, new Etiqueta(9, "servers", new Lista(10, items)));
        ByteArrayOutputStream b = new ByteArrayOutputStream();
        DataOutputStream out = new DataOutputStream(b);
        out.writeByte(10);
        out.writeUTF(nombreRaiz);
        escribir(out, 10, raiz);
        return b.toByteArray();
    }

    static int largo(DataInputStream in) throws IOException {
        int n = in.readInt();
        if (n < 0 || n > 1 << 24) throw new IOException("tamaño inválido en servers.dat");
        return n;
    }

    static Object leer(DataInputStream in, int tipo, int prof) throws IOException {
        if (prof > 64) throw new IOException("servers.dat anidado demasiado profundo");
        switch (tipo) {
            case 1: return in.readByte();
            case 2: return in.readShort();
            case 3: return in.readInt();
            case 4: return in.readLong();
            case 5: return in.readFloat();
            case 6: return in.readDouble();
            case 7: { byte[] a = new byte[largo(in)]; in.readFully(a); return a; }
            case 8: return in.readUTF();
            case 9: {
                int t = in.readUnsignedByte(), n = largo(in);
                List<Object> items = new ArrayList<>();
                for (int k = 0; k < n; k++) items.add(leer(in, t, prof + 1));
                return new Lista(t, items);
            }
            case 10: {
                List<Etiqueta> hijos = new ArrayList<>();
                for (int t; (t = in.readUnsignedByte()) != 0; ) { String nom = in.readUTF(); hijos.add(new Etiqueta(t, nom, leer(in, t, prof + 1))); }
                return hijos;
            }
            case 11: { int[] a = new int[largo(in)]; for (int k = 0; k < a.length; k++) a[k] = in.readInt(); return a; }
            case 12: { long[] a = new long[largo(in)]; for (int k = 0; k < a.length; k++) a[k] = in.readLong(); return a; }
            default: throw new IOException("tipo NBT desconocido " + tipo);
        }
    }

    @SuppressWarnings("unchecked")
    static void escribir(DataOutputStream out, int tipo, Object v) throws IOException {
        switch (tipo) {
            case 1 -> out.writeByte((Byte) v);
            case 2 -> out.writeShort((Short) v);
            case 3 -> out.writeInt((Integer) v);
            case 4 -> out.writeLong((Long) v);
            case 5 -> out.writeFloat((Float) v);
            case 6 -> out.writeDouble((Double) v);
            case 7 -> { byte[] a = (byte[]) v; out.writeInt(a.length); out.write(a); }
            case 8 -> out.writeUTF((String) v);
            case 9 -> { Lista l = (Lista) v; out.writeByte(l.tipo()); out.writeInt(l.items().size()); for (Object it : l.items()) escribir(out, l.tipo(), it); }
            case 10 -> { for (Etiqueta e : (List<Etiqueta>) v) { out.writeByte(e.tipo()); out.writeUTF(e.nombre()); escribir(out, e.tipo(), e.valor()); } out.writeByte(0); }
            case 11 -> { int[] a = (int[]) v; out.writeInt(a.length); for (int x : a) out.writeInt(x); }
            case 12 -> { long[] a = (long[]) v; out.writeInt(a.length); for (long x : a) out.writeLong(x); }
            default -> throw new IOException("tipo NBT desconocido " + tipo);
        }
    }
}
