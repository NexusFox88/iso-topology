package io.github.nexusfox88.isotopology;

import com.google.gson.JsonObject;
import com.intellij.ide.BrowserUtil;
import com.intellij.ide.trustedProjects.TrustedProjects;
import com.intellij.openapi.Disposable;
import com.intellij.openapi.application.ApplicationManager;
import com.intellij.openapi.editor.Document;
import com.intellij.openapi.editor.event.DocumentEvent;
import com.intellij.openapi.editor.event.DocumentListener;
import com.intellij.openapi.fileChooser.*;
import com.intellij.openapi.fileEditor.*;
import com.intellij.openapi.project.Project;
import com.intellij.openapi.util.Disposer;
import com.intellij.openapi.vfs.VirtualFile;
import com.intellij.ui.jcef.*;
import com.intellij.ui.components.JBLabel;
import com.intellij.util.ui.JBUI;

import javax.swing.*;
import java.awt.*;
import java.io.IOException;
import java.nio.file.*;
import java.util.Base64;
import java.util.Locale;
import java.util.concurrent.Future;

import static java.nio.charset.StandardCharsets.UTF_8;

final class PreviewPanel extends JPanel implements Disposable {
    private final Project project;
    private final LocalBridge engine;
    private final JBCefBrowser browser;
    private final JLabel name = new JBLabel("Architecture diagram");
    private final JButton reload = new JButton("Refresh");
    private final JRadioButton iso = new JRadioButton("Isometric", true);
    private final JRadioButton plan = new JRadioButton("Plan");
    private final JButton locate = new JButton("Go to source");
    private final JButton export = new JButton("Export SVG");
    private final JButton studio = new JButton("Open Studio");
    private final JButton confirm = new JButton("Continue in browser");
    private final JButton cancel = new JButton("Cancel");
    private final CardLayout cards = new CardLayout();
    private final JPanel actions = new JPanel(cards);
    private final JTextArea status = new JTextArea(1, 18);
    private final Timer debounce = new Timer(320, e -> render());
    private final DocumentListener listener = new DocumentListener() {
        @Override public void documentChanged(DocumentEvent event) {
            Document changed = event.getDocument();
            if (!SwingUtilities.isEventDispatchThread()) {
                SwingUtilities.invokeLater(() -> update(changed));
            } else update(changed);
        }
        private void update(Document changed) {
            if (!closed && changed == document) {
                reset("Updating preview…");
                debounce.restart();
            }
        }
    };
    private VirtualFile file;
    private Document document;
    private Future<?> task;
    private int revision;
    private int offset;
    private String svg, preview;
    private final Timer resize = new Timer(90, e -> fitPreview());
    private boolean closed, running, launching;

    PreviewPanel(Project project, Path binary) {
        super(new BorderLayout(0, 8));
        this.project = project;
        engine = new LocalBridge(binary);
        browser = JBCefApp.isSupported() ? new JBCefBrowser() : null;
        setBorder(JBUI.Borders.empty(10));
        var views = new ButtonGroup();
        views.add(iso);
        views.add(plan);
        var header = new JPanel(new BorderLayout(6, 8));
        name.setMinimumSize(new Dimension(40, 20));
        name.setFont(name.getFont().deriveFont(Font.BOLD));
        header.add(name, BorderLayout.CENTER);
        header.add(reload, BorderLayout.EAST);
        header.add(row(iso, plan, locate), BorderLayout.SOUTH);
        add(header, BorderLayout.NORTH);
        status.setLineWrap(true);
        status.setWrapStyleWord(true);
        status.setOpaque(false);
        status.setEditable(false);
        status.setFont(name.getFont().deriveFont(Font.PLAIN));
        var footer = new JPanel(new BorderLayout(0, 6));
        var details = new JScrollPane(status, JScrollPane.VERTICAL_SCROLLBAR_AS_NEEDED, JScrollPane.HORIZONTAL_SCROLLBAR_NEVER);
        details.setBorder(null);
        details.getViewport().setOpaque(false);
        details.setOpaque(false);
        footer.add(details, BorderLayout.NORTH);
        actions.add(row(export, studio), "normal");
        actions.add(row(confirm, cancel), "handoff");
        footer.add(actions, BorderLayout.SOUTH);
        add(footer, BorderLayout.SOUTH);
        if (browser != null) {
            resize.setRepeats(false);
            add(browser.getComponent(), BorderLayout.CENTER);
            browser.getComponent().addComponentListener(new java.awt.event.ComponentAdapter() {
                @Override public void componentResized(java.awt.event.ComponentEvent event) {
                    if (!closed && preview != null) resize.restart();
                }
            });
        }
        else add(new JBLabel("Embedded browser unavailable. Use Export SVG.", SwingConstants.CENTER));
        debounce.setRepeats(false);
        iso.addActionListener(e -> render());
        plan.addActionListener(e -> render());
        reload.addActionListener(e -> {
            if (file == null) current();
            else open(file);
        });
        locate.addActionListener(e -> {
            if (valid()) new OpenFileDescriptor(project, file, Math.min(offset, document.getTextLength())).navigate(true);
        });
        export.addActionListener(e -> export());
        studio.addActionListener(e -> studio(false));
        confirm.addActionListener(e -> studio(true));
        cancel.addActionListener(e -> {
            cards.show(actions, "normal");
            message("Studio stayed closed. You can keep editing here.");
            studio.requestFocusInWindow();
        });
        reset("Select a diagram, then choose Preview Architecture Diagram.");
    }

    private static JComponent row(AbstractButton... buttons) {
        var row = Box.createHorizontalBox();
        for (AbstractButton button : buttons) {
            if (row.getComponentCount() > 0) row.add(Box.createHorizontalStrut(5));
            row.add(button);
        }
        return row;
    }

    void current() {
        var files = FileEditorManager.getInstance(project).getSelectedFiles();
        if (files.length > 0 && PreviewAction.supported(files[0])) open(files[0]);
        else if (file != null) open(file);
    }

    void open(VirtualFile next) {
        if (closed || !TrustedProjects.isProjectTrusted(project)) {
            reset("Open a trusted project to preview a diagram.");
            return;
        }
        if (file != next && (running || launching)) {
            message("Stop Studio before opening another diagram.");
            return;
        }
        if (document != null) document.removeDocumentListener(listener);
        document = null;
        file = next;
        if (!PreviewAction.supported(file)) {
            reset("Select a local YAML or JSON diagram.");
            return;
        }
        name.putClientProperty("html.disable", Boolean.TRUE);
        name.setText(file.getName());
        if (file.getLength() > 2097152) {
            reset("This file exceeds 2 MiB. Open it in the CLI.");
            return;
        }
        document = FileDocumentManager.getInstance().getDocument(file);
        if (document != null) document.addDocumentListener(listener);
        render();
    }

    private boolean valid() {
        return !closed && !project.isDisposed() && document != null && PreviewAction.supported(file)
                && TrustedProjects.isProjectTrusted(project);
    }

    private void message(String text) {
        status.setRows(text.length() > 48 ? 3 : 1);
        status.getParent().revalidate();
        status.setText(text);
        status.setToolTipText(null);
        status.setCaretPosition(0);
    }

    private void reset(String text) {
        revision++;
        cards.show(actions, "normal");
        debounce.stop();
        if (task != null) task.cancel(true);
        svg = preview = null;
        offset = 0;
        export.setEnabled(false);
        locate.setText("Go to source");
        locate.setEnabled(valid());
        iso.setEnabled(valid());
        plan.setEnabled(valid());
        studio.setEnabled(running);
        if (browser != null) browser.getComponent().setVisible(false);
        message(text);
    }

    private String format() {
        String n = file.getName().toLowerCase(Locale.ROOT);
        return n.endsWith(".isotopo.json") ? "project" : n.endsWith(".json") ? "json" : "yaml";
    }

    private void render() {
        if (!valid()) {
            reset("Choose a local diagram in a trusted project.");
            return;
        }
        reset("Rendering locally…");
        int id = revision;
        String text = document.getText(), type = format(), view = iso.isSelected() ? "iso" : "top";
        task = ApplicationManager.getApplication().executeOnPooledThread(() -> {
            try {
                var result = engine.render(text, type, view);
                String image = result.has("svg") ? result.get("svg").getAsString() : null;
                String encoded = image == null ? null : Base64.getEncoder().encodeToString(image.getBytes(UTF_8));
                JsonObject issue = result.getAsJsonObject("error");
                if (issue == null && result.has("issues") && !result.getAsJsonArray("issues").isEmpty())
                    issue = result.getAsJsonArray("issues").get(0).getAsJsonObject();
                String info = issue == null ? null :
                        (issue.has("path") ? issue.get("path").getAsString() + " · " : "") + issue.get("message").getAsString();
                int position = info == null ? 0 : SourcePosition.offset(text, type.equals("project"), info);
                int count = result.has("nodes") ? result.getAsJsonArray("nodes").size() : 0;
                SwingUtilities.invokeLater(() -> {
                    if (revision != id || !valid()) return;
                    offset = position;
                    locate.setText(info == null ? "Go to source" : "Show issue");
                    if (image != null) {
                        svg = image;
                        export.setEnabled(true);
                        studio.setEnabled(running || (!launching && !type.equals("json")));
                        studio.setToolTipText(type.equals("json") ? "Studio opens YAML files and .isotopo.json projects." : "Edit the saved file in your browser");
                        if (browser != null) {
                            preview = encoded;
                            browser.getComponent().setVisible(true);
                            fitPreview();
                        }
                    }
                    message(info != null ? info : count + (count == 1 ? " device" : " devices") +
                            (FileDocumentManager.getInstance().isDocumentUnsaved(document) ? " · Unsaved" : " · Saved"));
                });
            } catch (Exception error) {
                SwingUtilities.invokeLater(() -> {
                    if (id == revision && valid()) message("Preview failed. " + error.getMessage());
                });
            }
        });
    }

    // JCEF may report the viewport in physical pixels on a Retina display.
    // Clamp the image to the tool window's logical bounds as well.
    private void fitPreview() {
        if (closed || preview == null || browser == null) return;
        var size = browser.getComponent().getSize();
        if (size.width <= 0 || size.height <= 0) return;
        var gc = browser.getComponent().getGraphicsConfiguration();
        double scale = gc == null ? 1 : Math.max(1, gc.getDefaultTransform().getScaleX());
        browser.loadHTML("""
            <!doctype html><meta charset="utf-8">
            <meta http-equiv="Content-Security-Policy" content="default-src 'none'; img-src data:; style-src 'unsafe-inline'">
            <style>body{margin:0;overflow:hidden;background:#%06x}
            img{width:min(100vw,%dpx);height:min(100vh,%dpx);display:block;object-fit:contain}</style>
            <img alt="Architecture diagram" src="data:image/svg+xml;base64,%s">
            """.formatted(getBackground().getRGB() & 0xffffff, (int)(size.width / scale), (int)(size.height / scale), preview));
    }

    private void export() {
        if (!valid() || svg == null) return;
        int id = revision;
        String filename = file.getName().replaceFirst("(?i)(\\.isotopo)?\\.[^.]+$", "")
                + (iso.isSelected() ? "-iso.svg" : "-plan.svg");
        var chooser = FileChooserFactory.getInstance().createSaveFileDialog(
                new FileSaverDescriptor("Export SVG", "Save the current view", "svg"), project);
        var target = chooser.save(file.getParent(), filename);
        if (target == null) return;
        if (id != revision || !valid() || svg == null) {
            message("The diagram changed. Export the current view again.");
            return;
        }
        try {
            writeNew(target.getFile().toPath(), svg);
            message("Saved " + target.getFile().getName());
        } catch (IOException error) {
            message("Choose a new SVG file. " + error.getMessage());
        }
    }

    static void writeNew(Path target, String svg) throws IOException {
        if (!target.getFileName().toString().toLowerCase(Locale.ROOT).endsWith(".svg"))
            throw new IOException("The filename must end in .svg.");
        Files.writeString(target, svg, UTF_8, StandardOpenOption.CREATE_NEW);
    }

    private void studio(boolean confirmed) {
        if (running) {
            engine.stopStudio();
            running = false;
            studio.setText("Open Studio");
            file.refresh(true, false);
            render();
            return;
        }
        if (!valid() || svg == null || launching) return;
        int id = revision;
        var manager = FileDocumentManager.getInstance();
        if (manager.isDocumentUnsaved(document)) {
            message("Save your changes in the IDE first, then open Studio.");
            return;
        }
        if (!confirmed) {
            message("Studio saves directly to " + file.getName() +
                    ". Stop Studio before you edit this file here again.");
            cards.show(actions, "handoff");
            cancel.requestFocusInWindow();
            return;
        }
        if (!confirm.isShowing()) return;
        cards.show(actions, "normal");
        Path source = file.toNioPath();
        launching = true;
        studio.setEnabled(false);
        message("Starting Studio…");
        ApplicationManager.getApplication().executeOnPooledThread(() -> {
            try {
                var url = engine.studio(source);
                SwingUtilities.invokeLater(() -> {
                    launching = false;
                    if (closed || !valid() || id != revision || manager.isDocumentUnsaved(document)) {
                        engine.stopStudio();
                        if (!closed) render();
                        return;
                    }
                    running = true;
                    studio.setEnabled(true);
                    studio.setText("Stop Studio");
                    message("Studio is editing this file.");
                    BrowserUtil.browse(url);
                });
            } catch (Exception error) {
                SwingUtilities.invokeLater(() -> {
                    launching = false;
                    if (closed) return;
                    studio.setEnabled(valid() && svg != null);
                    message("Could not start Studio. " + error.getMessage());
                });
            }
        });
    }

    @Override public void dispose() {
        closed = true;
        resize.stop();
        revision++;
        debounce.stop();
        if (document != null) document.removeDocumentListener(listener);
        if (task != null) task.cancel(true);
        engine.close();
        if (browser != null) Disposer.dispose(browser);
    }
}
