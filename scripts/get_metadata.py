import sys
import json
import requests

YOUTUBE_PLAYER_API = "https://www.youtube.com/youtubei/v1/player?key=AIzaSyC-5S9fzgHkB5GVaK6sZJrS0bKztc1v9Kw"  # публичный встроенный ключ

def fetch_metadata(video_id):
    payload = {
        "context": {
            "client": {
                "clientName": "WEB",
                "clientVersion": "2.20210721.00.00"
            }
        },
        "videoId": video_id
    }

    headers = {
        "Content-Type": "application/json",
        "User-Agent": "Mozilla/5.0"
    }

    try:
        response = requests.post(YOUTUBE_PLAYER_API, headers=headers, json=payload)
        data = response.json()

        details = data.get("videoDetails", {})
        micro = data.get("microformat", {}).get("playerMicroformatRenderer", {})

        return {
            "video_id": video_id,
            "title": details.get("title"),
            "author": details.get("author"),
            "duration_seconds": int(details.get("lengthSeconds", 0)),
            "keywords": details.get("keywords", []),
            "thumbnail": details.get("thumbnail", {}).get("thumbnails", [{}])[-1].get("url"),
            "upload_date": micro.get("uploadDate"),
            "source_url": f"https://www.youtube.com/watch?v={video_id}"
        }

    except Exception as e:
        return None

if __name__ == "__main__":
    video_id = sys.argv[1]
    meta = fetch_metadata(video_id)
    if meta:
        print(json.dumps(meta, ensure_ascii=False, indent=2))
    else:
        print("Failed to fetch metadata")

