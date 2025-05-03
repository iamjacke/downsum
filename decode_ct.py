import base64
import json
import argparse
from Crypto.Cipher import AES
from Crypto.Hash import MD5
from Crypto.Util.Padding import unpad

def evp_kdf(password: bytes, salt: bytes, key_len=32, iv_len=16):
    d = b""
    prev = b""
    while len(d) < (key_len + iv_len):
        prev = MD5.new(prev + password + salt).digest()
        d += prev
    return d[:key_len], d[key_len:key_len + iv_len]

def decode_ct(ct_b64: str, iv_hex: str, salt_hex: str, password: str):
    ct = base64.b64decode(ct_b64)
    iv = bytes.fromhex(iv_hex)
    salt = bytes.fromhex(salt_hex)
    key, _ = evp_kdf(password.encode(), salt)
    cipher = AES.new(key, AES.MODE_CBC, iv)
    decrypted = unpad(cipher.decrypt(ct), AES.block_size)
    return decrypted.decode("utf-8")

if __name__ == "__main__":
    parser = argparse.ArgumentParser(description="Decrypt AES-encoded ct (CryptoJS style)")
    parser.add_argument("ct", help="Base64-encoded ciphertext")
    parser.add_argument("iv", help="IV in hex")
    parser.add_argument("salt", help="Salt in hex")
    parser.add_argument("password", help="Password")

    args = parser.parse_args()
    try:
        result = decode_ct(args.ct, args.iv, args.salt, args.password)
        print(f"[✓] Decrypted result:\n{result}")
    except Exception as e:
        print(f"[✗] Error: {e}")

