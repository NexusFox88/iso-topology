package io.github.nexusfox88.isotopology;

import com.intellij.ide.plugins.PluginManagerCore;
import com.intellij.openapi.extensions.PluginId;
import com.intellij.openapi.project.DumbAware;
import com.intellij.openapi.project.Project;
import com.intellij.openapi.wm.ToolWindow;
import com.intellij.openapi.wm.ToolWindowFactory;
import com.intellij.ui.content.ContentFactory;

public final class DiagramWindow implements ToolWindowFactory, DumbAware {
    @Override public void createToolWindowContent(Project project, ToolWindow window) {
        var plugin = PluginManagerCore.getPlugin(PluginId.getId("io.github.nexusfox88.isotopology"));
        if (plugin == null) return;
        var panel = new PreviewPanel(project, plugin.getPluginPath().resolve("bin/isotopo"));
        var content = ContentFactory.getInstance().createContent(panel, "", false);
        content.setDisposer(panel);
        window.getContentManager().addContent(content);
        panel.current();
    }
}
