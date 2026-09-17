import os

from .base import *

DEBUG = True

ALLOWED_HOSTS = ['*']

DATABASES = {
    'default': {
        'ENGINE': 'django.db.backends.postgresql',
        'HOST': os.environ.get('DB_HOST', 'django-db'),
        'PORT': os.environ.get('DB_PORT', '5432'),
        'NAME': os.environ.get('DB_NAME', 'xmrall_django'),
        'USER': os.environ.get('DB_USER', 'xmrall'),
        'PASSWORD': os.environ.get('DB_PASSWORD', 'xmrall'),
    }
}

SECRET_KEY = os.environ.get('SECRET_KEY', 'django-insecure-docker-dev-key')

EMAIL_BACKEND = 'django.core.mail.backends.console.EmailBackend'

STATIC_URL = '/static/'

STATIC_ROOT = BASE_DIR / 'staticfiles'
