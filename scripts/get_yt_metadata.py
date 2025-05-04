import sys
import json
import requests

def extract_metadata(video_id):
    url = f"https://www.youtube.com/watch?v={video_id}"
    api_url = f"https://noembed.com/embed?url={url}"

    try:
        response = requests.get(api_url, timeout=10)
        if response.status_code != 200:
            return None

        data = response.json()
        return {
            "video_id": video_id,
            "title": data.get("title"),
            "author": data.get("author_name"),
            "provider": data.get("provider_name"),
            "thumbnail": data.get("thumbnail_url"),
            "source_url": url
        }

    except Exception as e:
        return None

if __name__ == "__main__":
    video_id = sys.argv[1]
    metadata = extract_metadata(video_id)
    if metadata:
        print(json.dumps(metadata, ensure_ascii=False, indent=2))
    else:
        print("Failed to fetch metadata")

