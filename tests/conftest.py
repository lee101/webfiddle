import os
import secrets
import sys
import tempfile
from pathlib import Path

_database = tempfile.TemporaryDirectory()
os.environ["WEBFIDDLE_DATABASE_PATH"] = os.path.join(_database.name, "users.db")
os.environ["SECRET_KEY"] = secrets.token_urlsafe(48)
sys.path.insert(0, str(Path(__file__).resolve().parents[1]))
