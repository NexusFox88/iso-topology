package dev.shop;

import jakarta.enterprise.context.ApplicationScoped;

@ApplicationScoped
public class RateCard {
    public int base() { return 225; }
    public int perHalfKilo() { return 85; }
}
