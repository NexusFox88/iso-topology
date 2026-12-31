package io.github.nexusfox88.topology;

import java.util.ArrayList;
import java.util.List;
import java.util.Map;
import java.util.TreeMap;

import org.eclipse.microprofile.config.ConfigProvider;
import org.jboss.jandex.DotName;

import io.quarkus.arc.deployment.CompletedApplicationClassPredicateBuildItem;
import io.quarkus.arc.deployment.ValidationPhaseBuildItem;
import io.quarkus.arc.processor.BeanInfo;
import io.quarkus.deployment.IsLocalDevelopment;
import io.quarkus.deployment.annotations.BuildStep;
import io.quarkus.deployment.builditem.ApplicationInfoBuildItem;
import io.quarkus.deployment.builditem.ApplicationIndexBuildItem;
import io.quarkus.devui.spi.page.CardPageBuildItem;
import io.quarkus.devui.spi.page.Page;

/** A development-time projection of resolved CDI injections. No runtime endpoint or bean instantiation. */
public final class TopologyProcessor {
    private static final DotName PATH = DotName.createSimple("jakarta.ws.rs.Path");
    private static final DotName DATASOURCE = DotName.createSimple("io.quarkus.agroal.DataSource");

    @BuildStep(onlyIf = IsLocalDevelopment.class)
    CardPageBuildItem topology(ValidationPhaseBuildItem validation, CompletedApplicationClassPredicateBuildItem app,
            ApplicationInfoBuildItem info, ApplicationIndexBuildItem index) {
        Map<String, Map<String, String>> components = new TreeMap<>();
        List<BeanInfo> owners = new ArrayList<>();
        List<Map<String, String>> edges = new ArrayList<>();
        int omitted = 0;
        for (var bean : validation.getContext().beans()) {
            var owner = bean.isClassBean() ? bean : bean.getDeclaringBean();
            if (owner == null || !owner.isClassBean() || !app.test(owner.getBeanClass())) {
                continue;
            }

            var name = owner.getBeanClass();
            var definition = index.getIndex().getClassByName(name);
            if (definition == null) {
                continue;
            }
            owners.add(bean);
            boolean rest = definition.hasDeclaredAnnotation(PATH);
            components.put(name.toString(), Map.of("id", name.toString(), "name", name.local(),
                    "kind", rest ? "rest-endpoint" : "bean", "layer", rest ? "entry" : "logic"));
        }
        for (var bean : owners) {
            var owner = bean.isClassBean() ? bean : bean.getDeclaringBean();
            String from = owner.getBeanClass().toString();
            for (var injection : bean.getAllInjectionPoints()) {
                if (injection.isDelegate()) {
                    continue;
                }
                var resolved = injection.getResolvedBean();
                if (resolved == null) {
                    omitted++;
                    continue;
                }
                String required = injection.getRequiredType().name().toString();
                if (required.equals("javax.sql.DataSource") || required.equals("io.agroal.api.AgroalDataSource")) {
                    var qualifier = injection.getRequiredQualifier(DATASOURCE);
                    String id = qualifier == null ? "<default>" : qualifier.value().asString();
                    String kind = qualifier == null
                            ? ConfigProvider.getConfig().getOptionalValue("quarkus.datasource.db-kind", String.class)
                                    .orElse("DataSource")
                            : "DataSource";
                    String label = qualifier != null ? id : ("h2".equalsIgnoreCase(kind) ? "H2" : kind);
                    String key = "db:" + id;
                    components.put(key, Map.of("id", key, "name", label, "kind", "database", "layer", "data"));
                    edges.add(Map.of("source", from, "target", key, "kind", "injects", "label", "DataSource"));
                    continue;
                }
                var target = resolved.isClassBean() ? resolved : resolved.getDeclaringBean();
                if (target == null || !components.containsKey(target.getBeanClass().toString())) {
                    omitted++;
                    continue;
                }
                String to = target.getBeanClass().toString();
                if (to.equals(from)) {
                    omitted++;
                    continue;
                }
                edges.add(Map.of("source", from, "target", to, "kind", "injects"));
            }
        }
        var card = new CardPageBuildItem();
        card.addPage(Page.webComponentPageBuilder().icon("font-awesome-solid:diagram-project")
                .title("Component map").componentLink("qwc-isotopo-map.js"));
        card.addBuildTimeData("componentMap", Map.of("application", info.getName(),
                "nodes", new ArrayList<>(components.values()), "edges", edges, "omitted", omitted));
        return card;
    }
}
