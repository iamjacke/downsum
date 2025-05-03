import json
import base64
import argparse
from Crypto.Cipher import AES
from Crypto.Hash import MD5
from Crypto.Util.Padding import unpad

def evp_kdf(password: bytes, salt: bytes, key_len=32, iv_len=16):
    data = b''
    prev = b''
    while len(data) < key_len + iv_len:
        md5 = MD5.new()
        md5.update(prev + password + salt)
        prev = md5.digest()
        data += prev
    return data[:key_len], data[key_len:key_len + iv_len]

def decrypt_cryptojs_token(token_b64: str, password: str) -> str:
    def safe_b64decode(data: str) -> bytes:
        padding = '=' * (-len(data) % 4)
        return base64.b64decode(data + padding)

    decoded = json.loads(safe_b64decode(token_b64))
    ct = base64.b64decode(decoded['ct'])
    iv = bytes.fromhex(decoded['iv'])
    salt = bytes.fromhex(decoded['s'])
    key, _ = evp_kdf(password.encode(), salt)
    cipher = AES.new(key, AES.MODE_CBC, iv)
    decrypted = unpad(cipher.decrypt(ct), AES.block_size)
    return decrypted.decode('utf-8')

if __name__ == "__main__":
    parser = argparse.ArgumentParser(description="Decrypt DownSub POST `data` token")
    parser.add_argument("token", help="Base64-encoded outer token")
    parser.add_argument("url", help="YouTube video URL used as key for outer layer")
    parser.add_argument("--key", default="zthxw34cdp6wfyxmpad38v52t3hsz6c5", help="Fixed Bt key for inner decryption")

    args = parser.parse_args()

    try:
        step1_b64 = decrypt_cryptojs_token(args.token, args.url)
        step2_json = decrypt_cryptojs_token(step1_b64, args.key)
        print("[✓] Decrypted inner JSON:")
        print(step2_json)
    except Exception as e:
        print(f"[✗] Decryption failed: {e}")

