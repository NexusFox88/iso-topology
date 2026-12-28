from django.urls import path

from .views import diagram, download

urlpatterns = [
    path("<str:kind>/<int:pk>/", diagram, name="diagram"),
    path("<str:kind>/<int:pk>/<str:revision>/<str:filename>", download, name="download"),
]
