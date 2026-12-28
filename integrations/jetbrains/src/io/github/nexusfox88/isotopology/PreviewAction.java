package io.github.nexusfox88.isotopology;

import com.intellij.ide.trustedProjects.TrustedProjects;
import com.intellij.openapi.actionSystem.*;
import com.intellij.openapi.project.DumbAwareAction;
import com.intellij.openapi.vfs.VirtualFile;
import com.intellij.openapi.wm.ToolWindowManager;

public final class PreviewAction extends DumbAwareAction {
    static boolean supported(VirtualFile file) {
        return file != null && file.isInLocalFileSystem() && file.isValid() && !file.isDirectory()
                && file.getName().matches("(?i).+\\.(json|ya?ml)");
    }

    @Override public ActionUpdateThread getActionUpdateThread() { return ActionUpdateThread.BGT; }

    @Override public void update(AnActionEvent event) {
        var project = event.getProject();
        event.getPresentation().setEnabledAndVisible(project != null && TrustedProjects.isProjectTrusted(project)
                && supported(event.getData(CommonDataKeys.VIRTUAL_FILE)));
    }

    @Override public void actionPerformed(AnActionEvent event) {
        var project = event.getProject();
        var file = event.getData(CommonDataKeys.VIRTUAL_FILE);
        if (project == null || !TrustedProjects.isProjectTrusted(project) || !supported(file)) return;
        var window = ToolWindowManager.getInstance(project).getToolWindow("iso-topology");
        if (window != null) window.show(() -> {
            var content = window.getContentManager().getSelectedContent();
            if (content != null && content.getComponent() instanceof PreviewPanel panel) panel.open(file);
        });
    }
}
