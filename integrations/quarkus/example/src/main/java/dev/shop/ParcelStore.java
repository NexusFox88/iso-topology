package dev.shop;

import jakarta.enterprise.context.ApplicationScoped;
import jakarta.inject.Inject;
import jakarta.ws.rs.NotFoundException;
import javax.sql.DataSource;
import java.sql.SQLException;

@ApplicationScoped
public class ParcelStore {
    @Inject DataSource db;

    public int weight(String id) throws SQLException {
        String query = "SELECT grams FROM (VALUES ('QK-104', 740), ('QK-105', 1250)) AS parcels(id, grams) WHERE id = ?";
        try (var connection = db.getConnection();
             var statement = connection.prepareStatement(query)) {
            statement.setString(1, id);
            try (var rows = statement.executeQuery()) {
                if (!rows.next()) throw new NotFoundException();
                return rows.getInt(1);
            }
        }
    }
}
