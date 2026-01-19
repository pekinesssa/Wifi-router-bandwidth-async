"""
URL configuration for bandwidth_processor app
"""
from django.urls import path
from . import views

urlpatterns = [
    path('process-bandwidth/', views.process_bandwidth_estimate, name='process_bandwidth'),
    path('health/', views.health_check, name='health_check'),
]
