package dev.shop;

import jakarta.enterprise.context.ApplicationScoped;
import jakarta.inject.Inject;

@ApplicationScoped
public class Dispatch {
    @Inject ParcelStore store;
    @Inject Postage postage;
    @Inject Tracking tracking;

    public String label(String id) throws java.sql.SQLException {
        int grams = store.weight(id);
        return "%s | %d g | %d cents | %s".formatted(id, grams, postage.cents(grams), tracking.code(id));
    }
}
