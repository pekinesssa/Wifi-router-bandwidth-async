"""
Django settings for async_service project.
"""

from pathlib import Path
import os

# Build paths inside the project like this: BASE_DIR / 'subdir'.
BASE_DIR = Path(__file__).resolve().parent.parent

# SECURITY WARNING: keep the secret key used in production secret!
SECRET_KEY = 'django-insecure-bandwidth-async-service-key-change-in-production'

# SECURITY WARNING: don't run with debug turned on in production!
DEBUG = True

ALLOWED_HOSTS = ['*']

# Application definition
INSTALLED_APPS = [
    'django.contrib.contenttypes',
    'django.contrib.auth',
    'bandwidth_processor',
]

MIDDLEWARE = [
    'django.middleware.security.SecurityMiddleware',
    'django.middleware.common.CommonMiddleware',
]

ROOT_URLCONF = 'async_service.urls'

TEMPLATES = []

WSGI_APPLICATION = 'async_service.wsgi.application'

# Database - not needed for this service
DATABASES = {}

# Internationalization
LANGUAGE_CODE = 'en-us'
TIME_ZONE = 'UTC'
USE_I18N = True
USE_TZ = True

# Default primary key field type
DEFAULT_AUTO_FIELD = 'django.db.models.BigAutoField'

# Main service configuration
MAIN_SERVICE_URL = os.environ.get('MAIN_SERVICE_URL', 'http://localhost:8080')
SERVICE_TOKEN = os.environ.get('SERVICE_TOKEN', 'ASYNC_TOKEN_12345678')
