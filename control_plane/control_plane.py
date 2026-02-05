"""
Control Plane: business logic and masking rules per client.
Decides what to mask (e.g. news vs sports, DraftKings SCTE-35).
"""
import os
from fastapi import FastAPI
from fastapi.middleware.cors import CORSMiddleware
from fastapi.responses import Response
import redis
from prometheus_client import Counter, generate_latest, CONTENT_TYPE_LATEST

app = FastAPI(title="Manifest Masking Control Plane")
app.add_middleware(CORSMiddleware, allow_origins=["*"], allow_methods=["*"])

REDIS_URL = os.getenv("REDIS_URL", "redis://redis:6379/0")
rules_hits = Counter("control_plane_rules_requests_total", "Total /rules requests")

# In-memory fallback when Redis is down
DEFAULT_RULES = {
    "mask_scte": True,
    "insert_ads": False,
    "codec_override": "h264",
}

CLIENT_OVERRIDES = {
    "news-channel": {"mask_scte": True, "insert_ads": False, "codec_override": "h264"},
    "sports-channel": {"mask_scte": False, "insert_ads": True, "codec_override": "h264"},
    "draftkings": {"mask_scte": False, "insert_ads": False, "codec_override": "h264"},
    "default": DEFAULT_RULES,
}


def get_redis():
    try:
        return redis.from_url(REDIS_URL, decode_responses=True)
    except Exception:
        return None


@app.get("/rules/{client_id}")
async def get_masking_rules(client_id: str):
    rules_hits.inc()
    r = get_redis()
    if r:
        try:
            key = f"rules:{client_id}"
            data = r.get(key)
            if data:
                import json
                return json.loads(data)
        except Exception:
            pass
    # Fallback to in-memory overrides
    return CLIENT_OVERRIDES.get(client_id, DEFAULT_RULES)


@app.get("/health")
async def health():
    return {"status": "ok"}


@app.get("/metrics")
async def metrics():
    return Response(
        content=generate_latest(),
        media_type=CONTENT_TYPE_LATEST,
    )
