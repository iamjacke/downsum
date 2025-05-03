import json
import base64
import argparse
import os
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

# --- CLI entry point ---
if __name__ == "__main__":
    parser = argparse.ArgumentParser(description="Encrypt token for get-info.downsub.com/<token>")
    parser.add_argument("input", help="Plaintext to encrypt, e.g. video ID like '7Oi5h2RNa0Q'")
    parser.add_argument("--key", default="zthxw34cdp6wfyxmpad38v52t3hsz6c5", help="Encryption key (default: DownSub fixed Bt)")
    args = parser.parse_args()

    # Step 3: Wrap input string in JSON quotes (very important!)
    json_string = json.dumps(args.input)

    # Step 4: Encrypt and print result
    token = encrypt_cryptojs_token(json_string, args.key)
    print("\n[✓] Encrypted token:")
    print(token)
    print(f"\n[🔗] Full GET URL:\nhttps://get-info.downsub.com/{token}")

