package io.github.nexusfox88.isotopology;

import com.google.gson.JsonObject;
import com.google.gson.JsonParser;

import java.io.IOException;
import java.net.URI;
import java.nio.file.Files;
import java.nio.file.Path;
import java.util.Set;
import java.util.concurrent.ConcurrentHashMap;
import java.util.concurrent.TimeUnit;

import static java.nio.charset.StandardCharsets.UTF_8;

/** One owner per tool window. Never launch a CLI from a project's PATH. */
final class LocalBridge implements AutoCloseable {
    private final Path executable;
    private final Set<Process> children = ConcurrentHashMap.newKeySet();
    private volatile boolean closed;
    private Process server;

    LocalBridge(Path executable) {
        this.executable = executable.toAbsolutePath();
    }

    private synchronized Process start(ProcessBuilder builder) throws IOException {
        if (closed) throw new IOException("Preview closed.");
        if (!Files.isExecutable(executable)) throw new IOException("Reinstall the plugin with its executable renderer.");
        Process process = builder.directory(executable.getParent().toFile())
                .redirectError(ProcessBuilder.Redirect.DISCARD).start();
        children.add(process);
        process.onExit().thenRun(() -> children.remove(process));
        return process;
    }

    JsonObject render(String source, String format, String projection) throws IOException, InterruptedException {
        if (source.length() > 2097152 || source.getBytes(UTF_8).length > 2097152)
            throw new IOException("This diagram exceeds 2 MiB. Open it in the CLI.");
        var request = new JsonObject();
        request.addProperty("protocol", 1);
        request.addProperty("operation", "render");
        request.addProperty("source", source);
        request.addProperty("format", format);
        request.addProperty("projection", projection);
        Process process = start(new ProcessBuilder(executable.toString(), "bridge"));
        try {
            process.onExit().orTimeout(30, TimeUnit.SECONDS).exceptionally(error -> {
                process.destroyForcibly();
                return null;
            });
            try (var stream = process.getOutputStream()) {
                stream.write(request.toString().getBytes(UTF_8));
            }
            byte[] raw = process.getInputStream().readNBytes(33554433);
            if (raw.length > 33554432) throw new IOException("Preview exceeds 32 MiB.");
            if (!process.waitFor(2, TimeUnit.SECONDS) || (process.exitValue() != 0 && process.exitValue() != 2))
                throw new IOException("Local renderer stopped. Retry the preview.");
            var reply = JsonParser.parseString(new String(raw, UTF_8)).getAsJsonObject();
            if (!reply.has("protocol") || reply.get("protocol").getAsInt() != 1 ||
                    (!reply.has("error") && (!reply.has("svg") || process.exitValue() != 0)))
                throw new IOException("Incompatible renderer. Reinstall the plugin.");
            return reply;
        } finally {
            if (process.isAlive()) process.destroyForcibly();
        }
    }

    URI studio(Path file) throws IOException, InterruptedException {
        Path temp = Files.createTempDirectory("isotopo-ide-");
        Path ready = temp.resolve("ready.json");
        Process process = null;
        try {
            var builder = new ProcessBuilder(executable.toString(), "studio", file.toAbsolutePath().toString());
            builder.redirectOutput(ProcessBuilder.Redirect.DISCARD);
            builder.environment().put("ISOTOPO_PORT", "0");
            builder.environment().put("ISOTOPO_STUDIO_READY_FILE", ready.toString());
            synchronized (this) {
                if (server != null && server.isAlive()) throw new IOException("Stop the current Studio first.");
                server = process = start(builder);
            }
            for (int i = 0; i < 200 && process.isAlive(); i++) {
                Thread.sleep(50);
                if (!Files.isRegularFile(ready)) continue;
                String text = Files.readString(ready);
                if (!text.trim().endsWith("}")) continue;
                var data = JsonParser.parseString(text).getAsJsonObject();
                URI uri = URI.create(data.get("url").getAsString());
                if (data.get("pid").getAsLong() != process.pid() ||
                        !Files.isSameFile(file, Path.of(data.get("source").getAsString())) ||
                        !uri.toString().matches("http://(127\\.0\\.0\\.1|\\[::1\\]):[0-9]+"))
                    throw new IOException("Invalid Studio address.");
                return uri;
            }
            throw new IOException("Studio did not start. Check the saved project.");
        } catch (IOException | InterruptedException | RuntimeException failure) {
            if (process != null) process.destroyForcibly();
            throw failure;
        } finally {
            Files.deleteIfExists(ready);
            Files.deleteIfExists(temp);
        }
    }

    synchronized void stopStudio() {
        if (server != null) server.destroyForcibly();
        server = null;
    }

    @Override public synchronized void close() {
        closed = true;
        for (Process child : children) child.destroyForcibly();
    }
}
