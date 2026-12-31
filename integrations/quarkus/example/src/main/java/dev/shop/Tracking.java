package dev.shop;

import jakarta.enterprise.context.ApplicationScoped;

@ApplicationScoped
public class Tracking {
    public String code(String id) {
        return "DESK-" + id.replace("-", "");
    }
}
