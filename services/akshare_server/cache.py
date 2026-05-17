import time
from threading import Lock

class TTLCache:
    def __init__(self):
        self._data = {}
        self._lock = Lock()

    def get(self, key):
        with self._lock:
            entry = self._data.get(key)
            if entry and time.time() < entry["expires"]:
                return entry["value"]
            return None

    def set(self, key, value, ttl_seconds):
        with self._lock:
            self._data[key] = {
                "value": value,
                "expires": time.time() + ttl_seconds,
            }

cache = TTLCache()
