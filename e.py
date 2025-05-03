import json
import base64
import argparse
from urllib.parse import urlparse, parse_qs
from Crypto.Cipher import AES
from Crypto.Hash import MD5
from Crypto.Util.Padding import pad
import os

def evp_kdf(password: bytes, salt: bytes, key_len=32, iv_len=16):
    data = b''
    prev = b''
    while len(data) < key_len + iv_len:
        md5 = MD5.new()
        md5.update(prev + password + salt)
        prev = md5.digest()
        data += prev
    return data[:key_len], data[key_len:key_len + iv_len]

def cryptojs_encrypt(plaintext: str, password: str) -> str:
    salt = os.urandom(8)
    key, iv = evp_kdf(password.encode(), salt)
    cipher = AES.new(key, AES.MODE_CBC, iv)
    ciphertext = cipher.encrypt(pad(plaintext.encode(), AES.block_size))
    result = {
        "ct": base64.b64encode(ciphertext).decode(),
        "iv": iv.hex(),
        "s": salt.hex()
    }
    return base64.b64encode(json.dumps(result).encode()).decode()

def extract_video_id(url: str) -> str:
    if 'youtu.be/' in url:
        return url.rsplit('/', 1)[-1]
    parsed = urlparse(url)
    return parse_qs(parsed.query).get('v', [None])[0]

if __name__ == "__main__":
    parser = argparse.ArgumentParser(description="Generate valid DownSub POST `data` token")
    parser.add_argument("url", help="YouTube video URL")
    parser.add_argument("--bt", default="zthxw34cdp6wfyxmpad38v52t3hsz6c5", help="Fixed Bt key (used inside inner JSON)")

    args = parser.parse_args()
    video_url = args.url.strip()
    fixed_key = args.bt.strip()

    video_id = extract_video_id(video_url)
    if not video_id:
        print("✗ Unable to extract video ID from URL.")
        exit(1)

    # Inner JSON
    payload1 = json.dumps({"n": video_id, "i": fixed_key})
    token1 = cryptojs_encrypt(payload1, fixed_key)

    # Outer encryption using full video URL as key
    token2 = cryptojs_encrypt(token1, video_url)

    # Final output
    print("\n[🔐] Encrypted POST `data` token:")
    print(token2)

    print("\n[📦] JSON body:")
    print(json.dumps({"url": video_url, "data": token2}, indent=2))

    print("\n[💻] CURL command:")
    print(f"""curl -X POST 'https://get.downsub.com/' \\
  -H 'Content-Type: application/json' \\
  -d '{{"url":"{video_url}","data":"{token2}"}}'""")

