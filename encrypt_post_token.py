import base64
import json
import argparse
import os
from Crypto.Cipher import AES
from Crypto.Util.Padding import pad
from Crypto.Hash import MD5
from Crypto.Random import get_random_bytes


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
def encrypt_cryptojs_token(plaintext: str, password: str) -> dict:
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
    return result #base64.b64encode(json.dumps(result, separators=(',', ':')).encode()).decode()

def aes_encrypt(plaintext: str, password: str) -> dict:
    print("repr:")
    print(repr(plaintext))
    salt = get_random_bytes(8)
    key, iv = evp_kdf(password.encode(), salt)
    cipher = AES.new(key, AES.MODE_CBC, iv)
    padded = pad(plaintext.encode(), AES.block_size)
    ct = cipher.encrypt(padded)
    return {
        "ct": base64.b64encode(ct).decode(),
        "iv": iv.hex(),
        "s": salt.hex()
    }

def vt_decode(token: str) -> str:
    """
    Аналог JS-функции Vt: заменяет символы, добавляет padding, декодирует из base64.
    """
    # Step 1: Base64URL → Standard Base64
    token = token.replace('-', '+').replace('_', '/')
    
    # Step 2: Add padding if missing (JS logic uses substr to add max 3 =)
    padding_needed = (4 - len(token) % 4) % 4
    token += '=' * padding_needed
    return token

def main(video_url: str):
    # Step 1: inner encryption (quoted)
    quoted_url = json.dumps(video_url)  # this adds double-quotes around URL
    inner = encrypt_cryptojs_token(quoted_url, "zthxw34cdp6wfyxmpad38v52t3hsz6c5")
    inner_json = json.dumps(inner, separators=(',', ':')).encode()
    inner_b64 = base64.b64encode(inner_json).decode()
    print("[RAW inner JSON]:", inner_json)
    print("[RAW inner JSON len]:", len(inner_json))
    print("[ENCODED inner_b64]:", inner_b64)
    print("[inner_b64 len]:", len(inner_b64))


    inner_b64 = f'"{inner_b64}"'

    print("\n[📦] First Encrypted Token:")
    # Step 2: outer encryption
    outer = encrypt_cryptojs_token(inner_b64, video_url)
    outer_json = (json.dumps(outer, separators=(',', ':'))).encode()
    token = base64.b64encode(outer_json).decode()
    
    print("\n[📦] Final Encrypted Token:")
    print(token)

    print("\n[📡] Curl POST:")
    print(f"""curl 'https://get.downsub.com/' \\
  -H 'Content-Type: application/x-www-form-urlencoded' \\
  --data-raw '{{"url":"{video_url}","data":"{token}"}}'""")


# Example usage
if __name__ == "__main__":
    parser = argparse.ArgumentParser(description="")
    parser.add_argument("video_url", help="")

    args = parser.parse_args()
    result = main(args.video_url)

