import json
import base64
import argparse
import os
import time
import requests
import sys
from Crypto.Cipher import AES
from Crypto.Hash import MD5
from Crypto.Util.Padding import pad

# --- Step 1: KDF — PBKDF-compatible key derivation (EVP_BytesToKey) ---
def evp_kdf(password: bytes, salt: bytes, key_len=32, iv_len=16):
    data = b''
    prev = b''
    while len(data) < key_len + iv_len:
        md5 = MD5.new()
        md5.update(prev + password + salt)
        prev = md5.digest()
        data += prev
    return data[:key_len], data[key_len:key_len + iv_len]

# --- Step 2: AES encrypt and format like CryptoJS ---
def encrypt_cryptojs_token(plaintext: str, password: str) -> str:
    salt = os.urandom(8)
    key, iv = evp_kdf(password.encode(), salt)
    cipher = AES.new(key, AES.MODE_CBC, iv)
    ciphertext = cipher.encrypt(pad(plaintext.encode(), AES.block_size))
    result = {
        "ct": base64.b64encode(ciphertext).decode(),
        "iv": iv.hex(),
        "s": salt.hex()
    }
    # ⚠️ DownSub uses compact JSON
    return base64.b64encode(json.dumps(result, separators=(',', ':')).encode()).decode()

# --- Step 3: Fetch video info with retries ---
def fetch_video_info(video_url: str, max_retries: int = 3, base_timeout: int = 30) -> dict:
    """Fetch video info with exponential backoff retry logic"""
    
    for attempt in range(max_retries):
        try:
            # Увеличиваем таймаут с каждой попыткой
            timeout = base_timeout * (2 ** attempt)
            print(f"[ℹ️] Попытка {attempt + 1}/{max_retries}, таймаут: {timeout}с", file=sys.stderr)
            
            response = requests.get(video_url, timeout=timeout)
            response.raise_for_status()
            
            # Здесь должна быть логика извлечения title из YouTube страницы
            # Для демонстрации возвращаем заглушку
            video_id = video_url.split('v=')[-1]
            title = f"Video {video_id}"  # Заглушка, нужно заменить реальной логикой
            
            return {
                "title": title,
                "token": encrypt_cryptojs_token(video_id, "zthxw34cdp6wfyxmpad38v52t3hsz6c5")
            }
            
        except requests.exceptions.Timeout as e:
            print(f"[⚠️] Таймаут на попытке {attempt + 1}: {e}", file=sys.stderr)
            if attempt < max_retries - 1:
                backoff = 2 ** attempt
                print(f"[⏳] Ожидание {backoff}с перед следующей попыткой...", file=sys.stderr)
                time.sleep(backoff)
            else:
                raise
                
        except requests.exceptions.RequestException as e:
            print(f"[❌] Ошибка сети на попытке {attempt + 1}: {e}", file=sys.stderr)
            if attempt < max_retries - 1:
                backoff = 2 ** attempt
                print(f"[⏳] Ожидание {backoff}с перед следующей попыткой...", file=sys.stderr)
                time.sleep(backoff)
            else:
                raise
                
        except Exception as e:
            print(f"[💥] Неожиданная ошибка: {e}", file=sys.stderr)
            raise
    
    raise Exception(f"Не удалось получить информацию о видео после {max_retries} попыток")

# --- CLI entry point ---
if __name__ == "__main__":
    parser = argparse.ArgumentParser(description="Encrypt token for get-info.downsub.com/<token>")
    parser.add_argument("input", help="Plaintext to encrypt, e.g. video ID like '7Oi5h2RNa0Q'")
    parser.add_argument("--key", default="zthxw34cdp6wfyxmpad38v52t3hsz6c5", help="Encryption key (default: DownSub fixed Bt)")
    parser.add_argument("--retries", type=int, default=3, help="Maximum number of retries for network requests")
    args = parser.parse_args()

    try:
        # Step 3: Wrap input string in JSON quotes (very important!)
        json_string = json.dumps(args.input)

        # Step 4: Encrypt and print result
        token = encrypt_cryptojs_token(json_string, args.key)
        
        # Step 5: Fetch video info with retries
        video_info = fetch_video_info(f"https://www.youtube.com/watch?v={args.input}", args.retries)
        
        # Step 6: Output in JSON format for Go service
        result = {
            "title": video_info["title"],
            "token": video_info["token"]
        }
        
        print(json.dumps(result))
        
    except Exception as e:
        print(f"Error: {e}", file=sys.stderr)
        exit(1)
