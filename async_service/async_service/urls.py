"""
URL configuration for async_service project.
"""
from django.urls import path, include

urlpatterns = [
    path('api/', include('bandwidth_processor.urls')),
]
