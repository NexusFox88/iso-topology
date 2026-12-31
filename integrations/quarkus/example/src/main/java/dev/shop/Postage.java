package dev.shop;

import jakarta.enterprise.context.ApplicationScoped;
import jakarta.inject.Inject;

@ApplicationScoped
public class Postage {
    @Inject RateCard rates;

    public int cents(int grams) {
        return rates.base() + ((grams + 499) / 500) * rates.perHalfKilo();
    }
}
