import os
import threading
import time
from concurrent.futures import ThreadPoolExecutor, as_completed

import requests
from flask import Flask, abort, render_template, request
from requests.adapters import HTTPAdapter
from urllib3 import Retry


app = Flask(__name__)

_session = requests.Session()
_adapter = HTTPAdapter(
    pool_connections=50,
    pool_maxsize=50,
    max_retries=Retry(total=2, backoff_factor=0.2, status_forcelist=[429, 500, 502, 503, 504]),
)
_session.mount("https://", _adapter)
_session.mount("http://", _adapter)

_executor = ThreadPoolExecutor(max_workers=3)
_cache = {}
_cache_lock = threading.RLock()
_cache_duration_seconds = 2 * 60 * 60  # 2 hours


def _merge_lists(existing, extra):
    seen = set()
    merged = []

    for source in (existing or []), (extra or []):
        for item in source or []:
            cleaned = (item or "").strip()
            if cleaned and cleaned not in seen:
                seen.add(cleaned)
                merged.append(cleaned)

    return merged


def _fetch_from_free_dictionary(word):
    url = f"https://api.dictionaryapi.dev/api/v2/entries/en/{word}"
    try:
        response = _session.get(url, timeout=8)
    except requests.RequestException as exc:
        raise RuntimeError("failed to fetch word data") from exc

    if response.status_code == 404:
        raise RuntimeError("word not found")
    if response.status_code != 200:
        raise RuntimeError("dictionary API request failed")

    try:
        entries = response.json()
    except ValueError as exc:
        raise RuntimeError("failed to parse dictionary data") from exc

    if not entries:
        raise RuntimeError("no definitions found")

    return entries


def _fetch_from_datamuse(word, rel_type):
    url = f"https://api.datamuse.com/words?rel_{rel_type}={word}&max=20"
    try:
        response = _session.get(url, timeout=5)
        if response.status_code != 200:
            return []
        payload = response.json()
    except requests.RequestException:
        return []
    except ValueError:
        return []

    result = []
    for item in payload:
        candidate = item.get("word", "").strip()
        if candidate and candidate != word and len(candidate) > 1:
            result.append(candidate)
    return result


def _collect_terms(entries, word):
    synonyms = []
    antonyms = []
    synonym_seen = set()
    antonym_seen = set()

    for entry in entries:
        for meaning in entry.get("meanings", []):
            for term in meaning.get("synonyms", []):
                cleaned = (term or "").strip()
                if cleaned and cleaned != word and cleaned not in synonym_seen:
                    synonym_seen.add(cleaned)
                    synonyms.append(cleaned)
            for term in meaning.get("antonyms", []):
                cleaned = (term or "").strip()
                if cleaned and cleaned != word and cleaned not in antonym_seen:
                    antonym_seen.add(cleaned)
                    antonyms.append(cleaned)
            for definition in meaning.get("definitions", []):
                for term in definition.get("synonyms", []):
                    cleaned = (term or "").strip()
                    if cleaned and cleaned != word and cleaned not in synonym_seen:
                        synonym_seen.add(cleaned)
                        synonyms.append(cleaned)
                for term in definition.get("antonyms", []):
                    cleaned = (term or "").strip()
                    if cleaned and cleaned != word and cleaned not in antonym_seen:
                        antonym_seen.add(cleaned)
                        antonyms.append(cleaned)

    return synonyms, antonyms


def _fetch_word_data(word):
    futures = {
        _executor.submit(_fetch_from_free_dictionary, word): "dictionary",
        _executor.submit(_fetch_from_datamuse, word, "syn"): "synonyms",
        _executor.submit(_fetch_from_datamuse, word, "ant"): "antonyms",
    }

    entries = None
    synonyms = []
    antonyms = []

    for future in as_completed(futures):
        kind = futures[future]
        try:
            result = future.result()
        except Exception as exc:
            if kind == "dictionary":
                raise exc
            continue

        if kind == "dictionary":
            entries = result
        elif kind == "synonyms":
            synonyms = result
        elif kind == "antonyms":
            antonyms = result

    if entries is None:
        raise RuntimeError("failed to fetch dictionary entries")

    for entry in entries:
        for meaning in entry.get("meanings", []):
            meaning["synonyms"] = _merge_lists(meaning.get("synonyms"), synonyms)
            meaning["antonyms"] = _merge_lists(meaning.get("antonyms"), antonyms)
            for definition in meaning.get("definitions", []):
                definition["synonyms"] = _merge_lists(definition.get("synonyms"), synonyms)
                definition["antonyms"] = _merge_lists(definition.get("antonyms"), antonyms)

    return entries


def _get_cached_entries(word):
    with _cache_lock:
        cached = _cache.get(word)
        if cached and (time.time() - cached["timestamp"]) < _cache_duration_seconds:
            return cached["data"]
    return None


def _store_cache(word, data):
    with _cache_lock:
        _cache[word] = {"data": data, "timestamp": time.time()}


def _render_page(word="", entries=None, error_message=""):
    entries = entries or []
    synonyms, antonyms = _collect_terms(entries, word)
    return render_template(
        "index_python.html",
        Word=word,
        WordData=entries,
        Synonyms=synonyms,
        Antonyms=antonyms,
        HasResult=bool(entries or error_message),
        Error=error_message,
    )


@app.get("/")
def home():
    return _render_page()


@app.post("/search")
def search():
    word = (request.form.get("word") or "").strip().lower()
    if not word:
        abort(400, description="word is required")

    cached = _get_cached_entries(word)
    if cached:
        return _render_page(word, cached)

    try:
        entries = _fetch_word_data(word)
    except RuntimeError as exc:
        return _render_page(word, error_message=str(exc)), 200

    _store_cache(word, entries)
    return _render_page(word, entries)


def main():
    port = int(os.environ.get("PORT", "8088"))
    app.run(host="0.0.0.0", port=port, debug=False)


if __name__ == "__main__":
    main()
