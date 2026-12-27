package io.github.nexusfox88.isotopology;

import com.google.gson.JsonParser;
import java.io.IOException;
import java.net.http.*;
import java.nio.file.*;
import java.time.Duration;
import java.util.concurrent.TimeUnit;

/** Runs against the extracted distribution, with no IDE settings or live project. */
public final class PluginCheck {
    public static void main(String[] args) throws Exception {
        Path temp = Path.of(args[0]);
        Path files = Path.of("docs/assets/office-network");
        Path project = temp.resolve("Office Network.isotopo.json");
        Files.copy(files.resolve("office-network.isotopo.json"), project);
        String original = Files.readString(project);
        LocalBridge engine = new LocalBridge(temp.resolve("iso-topology/bin/isotopo"));
        ProcessHandle studio;
        try (engine) {
            String before = Files.readString(files.resolve("before.isotopo.json"));
            for (String view : new String[]{"iso", "top"}) {
                String name = view.equals("iso") ? "office-network.svg" : "office-network-flat.svg";
                var result = engine.render(original, "project", view);
                assert result.getAsJsonArray("nodes").size() == 9;
                String image = result.get("svg").getAsString();
                assert !image.equals(engine.render(before, "project", view).get("svg").getAsString());
                Path destination = temp.resolve(name);
                PreviewPanel.writeNew(destination, image);
                try {
                    PreviewPanel.writeNew(destination, "unexpected");
                    throw new AssertionError("existing export overwritten");
                } catch (FileAlreadyExistsException expected) {}
                assert Files.mismatch(destination, files.resolve(name)) == -1;
                System.out.println(view + " matches published SVG and refuses overwrite");
            }
            try {
                PreviewPanel.writeNew(project, "unexpected");
                throw new AssertionError("invalid target accepted");
            } catch (IOException expected) {}
            String broken = "nodes:\n  bad: [";
            var envelope = JsonParser.parseString(original).getAsJsonObject();
            envelope.addProperty("source", broken);
            for (boolean wrapped : new boolean[]{false, true}) {
                String text = wrapped ? envelope.toString() : broken;
                var issue = engine.render(text, wrapped ? "project" : "yaml", "iso").getAsJsonObject("error");
                assert SourcePosition.offset(text, wrapped, issue.get("message").getAsString()) == text.indexOf("  bad");
            }
            String escaped = "{\"source\":\"# \\u6d4b\\n  bad: [\"}";
            assert SourcePosition.offset(escaped, true, "line 2") == escaped.indexOf("  bad");
            System.out.println("YAML and escaped project diagnostics locate the second line");
            var url = engine.studio(project);
            try (var client = HttpClient.newHttpClient()) {
                var response = client.send(HttpRequest.newBuilder(url).timeout(Duration.ofSeconds(5)).build(),
                        HttpResponse.BodyHandlers.discarding());
                assert response.statusCode() == 200 : response.statusCode();
            }
            studio = ProcessHandle.current().children().filter(ProcessHandle::isAlive).findFirst().orElseThrow();
            try {
                engine.studio(project);
                throw new AssertionError("second Studio server");
            } catch (IOException expected) {}
        }
        studio.onExit().get(5, TimeUnit.SECONDS);
        assert !studio.isAlive();
        assert original.equals(Files.readString(project));
        try {
            engine.render(original, "project", "iso");
            throw new AssertionError("closed renderer started");
        } catch (IOException expected) {}
        System.out.println("Studio responded on loopback, exited on disposal and left the project unchanged");
    }
}
