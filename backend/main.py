import sys
import os
import json
import logging
import urllib.parse
import requests
from encrypt_post_token import main as encrypt_main
from urllib.parse import urlparse, parse_qs
# YouTube transcript API imports
from youtube_transcript_api import YouTubeTranscriptApi
from youtube_transcript_api.formatters import TextFormatter
from youtube_transcript_api.formatters import SRTFormatter
from youtube_transcript_api._errors import TranscriptsDisabled, NoTranscriptFound
from youtube_transcript_api.proxies import GenericProxyConfig

import time
from contextlib import contextmanager

@contextmanager
def log_duration(label: str, logger):
    start = time.time()
    try:
        yield
    finally:
        end = time.time()
        # logger.info(f"[TIMER] {label} took {end - start:.2f} seconds")

def fetch_transcript_from_youtube(video_id: str, lang_priority=["en", "ru"]) -> tuple[str, str]:
    ytt_api = YouTubeTranscriptApi(
        proxy_config=GenericProxyConfig(
            http_url="http://package-294406-sessionid-dlLX7mbGduL6zYZB-sessionlength-300:1SyaJyxuJREqEm9r@proxy.soax.com:5000",
            https_url="https://package-294406-sessionid-dlLX7mbGduL6zYZB-sessionlength-300:1SyaJyxuJREqEm9r@proxy.soax.com:5000",
        )
    )
    transcript_list = ytt_api.list(video_id)
    print(transcript_list)
    try:
        transcript = ytt_api.fetch(video_id, languages=lang_priority)
        text = TextFormatter().format_transcript(transcript)
        srt = SRTFormatter().format_transcript(transcript)
        return text, srt
    except TranscriptsDisabled:
        logger.warning("Transcripts are disabled for this video.")
    except NoTranscriptFound:
        logger.warning("No transcript found for this video.")
    except Exception as e:
        logger.error(f"Error fetching transcript: {e}")
    return None

# Setup logging
logging.basicConfig(format='[%(levelname)s] %(message)s', level=logging.INFO)
logger = logging.getLogger(__name__)

def get_video_id(youtube_url: str) -> str:
    query = parse_qs(urlparse(youtube_url).query)
    return query.get("v", [None])[0]

def call_encrypt_post_token(url: str) -> str:
    return encrypt_main(url)

def sanitize_filename(name: str) -> str:
    return "".join(c if c.isalnum() or c in " ._-" else "_" for c in name).strip()

def save_subtitle_file(video_id: str, ext: str, content: str):
    dir_path = os.path.join("storage", video_id)
    os.makedirs(dir_path, exist_ok=True)
    file_path = os.path.join(dir_path, f"subtitle.{ext}")
    with open(file_path, "w", encoding="utf-8") as f:
        f.write(content)
    # logger.info(f"Saved to {file_path}")
    return file_path

def download_subtitle(title: str, token: str, video_id: str):
    base_url = "https://download.subtitle.to/"
    encoded_title = urllib.parse.quote(title)

    results = {}
    for ext in ["txt", "srt"]:
        download_url = f"{base_url}?title={encoded_title}&url={token}&type={ext}"
        logger.info(f"Downloading {ext.upper()} from: {download_url}")
        response = requests.get(download_url, timeout=30)
        if response.status_code == 200:
            path = save_subtitle_file(video_id, ext, response.text)
            results[ext] = path
        # else:
        #    logger.error(f"Failed to download .{ext} subtitles: HTTP {response.status_code}")
    return results

def execute_downsub_request(url: str, output_type: str = None):
    video_id = get_video_id(url)
    if not video_id:
        logger.error("Failed to extract video ID.")
        return

    logger.info(f"Encrypting token for: {url}")
    with log_duration("Encrypt token", logger):
        token = call_encrypt_post_token(url)

    headers = {'Content-Type': 'application/x-www-form-urlencoded'}
    payload = {"url": url, "data": token}

    logger.info("Sending request to https://get.downsub.com")
    with log_duration("POST request to downsub", logger):
        response = requests.post('https://get.downsub.com', headers=headers, json=payload, timeout=30)

    with log_duration("Parsing response JSON", logger):
        try:
            response_data = response.json()
        except requests.JSONDecodeError:
            logger.error("Failed to parse JSON response.")
            return

    if response_data.get('state') == 0:
        logger.error(f"Error: {response_data.get('message', 'Unknown error')}")
        return

    subtitles = response_data.get("subtitles", [])
    title = response_data.get("title", "subtitle")
    logger.warning(response_data)

    if not subtitles:
        logger.warning("No subtitles found.")
        print(json.dumps({"title": title, "status": "404"}))
        return

    subtitle_token = subtitles[0].get("url")
    if subtitle_token:
        with log_duration("Output JSON or download (not used here)", logger):
            print(json.dumps({"title": title, "status": "200", "token": subtitle_token}))
            # download_subtitle(title, subtitle_token, video_id)
    else:
        logger.error("Subtitle token not found.")

    # ✅ Fallback: attempt YouTubeTranscriptApi if no token-based subtitles
    # logger.info("Attempting to fetch transcript from YouTubeTranscriptApi")
    # ✅ Fallback: attempt YouTubeTranscriptApi if no token-based subtitles
    # with log_duration("Fetch YouTubeTranscriptApi", logger):
    #     txt, srt = fetch_transcript_from_youtube(video_id)
    # if txt:
    #     logger.info("Successfully fetched transcript from YouTubeTranscriptApi.")
    #     with log_duration("Save transcript file", logger):
    #         print("\n--- TXT: First 50 lines ---")
    #         print("\n".join(txt.splitlines()[:50]))# 

    #         print("\n--- SRT: First 50 lines ---")
    #         print("\n".join(srt.splitlines()[:50]))
    #         # #save_subtitle_file(video_id, "txt", yt_transcript)
    # else:
    #     logger.warning("Failed to fetch transcript from YouTubeTranscriptApi.")

# CLI Entry Point
if __name__ == "__main__":
    import argparse

    parser = argparse.ArgumentParser(description="Download and manage subtitles from DownSub")
    parser.add_argument("url", help="YouTube video URL")
    parser.add_argument("--type", choices=["txt", "srt"], help="Show downloaded subtitle content")

    args = parser.parse_args()
    execute_downsub_request(args.url, output_type=args.type)

