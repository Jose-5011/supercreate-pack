package mx.supercreate.actualizador;

import java.awt.*;
import java.io.*;
import java.nio.charset.StandardCharsets;
import javax.swing.*;
import javax.swing.border.EmptyBorder;
import javax.swing.plaf.basic.BasicProgressBarUI;

/**
 * Ventana de progreso. Corre en su PROPIO proceso (lo lanza Nucleo): tocar AWT dentro del proceso del juego
 * rompe a Minecraft, que fija java.awt.headless=true después de nuestro premain.
 * Protocolo por stdin, una línea cada vez: "texto|pct" o "FIN". Si stdin se cierra (el juego murió), se cierra sola.
 */
public final class Ventana {
    public static void main(String[] args) throws Exception {
        JLabel[] estado = new JLabel[1];
        JProgressBar[] barra = new JProgressBar[1];
        JFrame[] f = new JFrame[1];
        SwingUtilities.invokeAndWait(() -> {
            Color carbon = new Color(0x2B2B2B), texto = new Color(0xEDE6DA), laton = new Color(0xC8963E), verde = new Color(0x9BE15D), cobre = new Color(0xB87333);
            Font base = new JLabel().getFont();
            JLabel titulo = new JLabel("SuperCreate");
            titulo.setForeground(laton);
            titulo.setFont(base.deriveFont(Font.BOLD, 22f));
            JPanel raya = new JPanel(); // detalle cobre bajo el título
            raya.setBackground(cobre);
            raya.setPreferredSize(new Dimension(40, 2));
            JPanel cabeza = new JPanel(new BorderLayout(0, 6));
            cabeza.setOpaque(false);
            cabeza.add(titulo, BorderLayout.CENTER);
            cabeza.add(raya, BorderLayout.SOUTH);
            estado[0] = new JLabel(" ");
            estado[0].setForeground(texto);
            estado[0].setFont(base.deriveFont(Font.PLAIN, 13f));
            barra[0] = new JProgressBar(0, 100);
            barra[0].setUI(new BasicProgressBarUI());
            barra[0].setForeground(verde);
            barra[0].setBackground(new Color(0x3A3A3A));
            barra[0].setBorderPainted(false);
            barra[0].setPreferredSize(new Dimension(380, 12));
            JPanel p = new JPanel(new BorderLayout(0, 10));
            p.setBackground(carbon);
            p.setBorder(new EmptyBorder(16, 20, 18, 20));
            p.add(cabeza, BorderLayout.NORTH);
            p.add(estado[0], BorderLayout.CENTER);
            p.add(barra[0], BorderLayout.SOUTH);
            f[0] = new JFrame("SuperCreate");
            f[0].setUndecorated(true);
            f[0].setContentPane(p);
            f[0].setSize(420, 140);
            f[0].setLocationRelativeTo(null);
            f[0].setAlwaysOnTop(true);
            f[0].setVisible(true);
        });
        try (BufferedReader in = new BufferedReader(new InputStreamReader(System.in, StandardCharsets.UTF_8))) {
            for (String l; (l = in.readLine()) != null && !l.equals("FIN"); ) {
                int k = l.lastIndexOf('|'), pct = 0;
                try { pct = Integer.parseInt(l.substring(k + 1).trim()); } catch (RuntimeException e) { k = l.length(); }
                String t = k < 0 ? l : l.substring(0, k);
                int pc = Math.max(0, Math.min(100, pct));
                SwingUtilities.invokeLater(() -> { estado[0].setText(t); barra[0].setValue(pc); });
            }
        }
        System.exit(0); // FIN o stdin cerrado: los hilos de Swing no deben mantener vivo el proceso
    }
}
