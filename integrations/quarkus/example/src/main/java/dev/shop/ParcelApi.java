package dev.shop;

import jakarta.inject.Inject;
import jakarta.ws.rs.GET;
import jakarta.ws.rs.Path;
import jakarta.ws.rs.PathParam;
import jakarta.ws.rs.Produces;
import jakarta.ws.rs.core.MediaType;

@Path("/parcels")
public class ParcelApi {
    @Inject Dispatch dispatch;

    @GET
    @Path("/{id}")
    @Produces(MediaType.TEXT_PLAIN)
    public String label(@PathParam("id") String id) throws java.sql.SQLException {
        return dispatch.label(id);
    }
}
