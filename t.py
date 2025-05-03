#!/usr/bin/env python3
import argparse, json, os, base64
from Crypto.Cipher import AES
from Crypto.Hash import MD5
from Crypto.Util.Padding import pad

def evp_bytes_to_key(password: bytes, salt: bytes, key_len: int, iv_len: int):
    data = b''
    prev = b''
    while len(data) < key_len + iv_len:
        md5 = MD5.new()
        md5.update(prev + password + salt)
        prev = md5.digest()
        data += prev
    return data[:key_len], data[key_len:key_len+iv_len]

def cryptojs_encrypt(plaintext: bytes, password: bytes) -> str:
    salt = os.urandom(8)
    key, iv = evp_bytes_to_key(password, salt, 32, 16)
    cipher = AES.new(key, AES.MODE_CBC, iv)
    ciphertext = cipher.encrypt(pad(plaintext, AES.block_size))
    result = b"Salted__" + salt + ciphertext
    return base64.b64encode(result).decode()

def main():
    parser = argparse.ArgumentParser(description="DownSub token generator")
    parser.add_argument("url", help="YouTube video URL")
    args = parser.parse_args()
    video_url = args.url.strip()

    # Фиксированный ключ, используемый DownSub (замените на реальное значение)
    fixed_key = b"zthxw34cdp6wfyxmpad38v52t3hsz6c5"

    # Генерация токена для GET
    token_get = cryptojs_encrypt(video_url.encode('utf-8'), fixed_key)

    # Генерация шифрования для POST
    # 1-й этап: JSON с URL и ключом
    data1 = json.dumps({"url": video_url, "k": fixed_key.decode('utf-8')})
    enc1 = cryptojs_encrypt(data1.encode('utf-8'), fixed_key)
    # 2-й этап: шифруем результат 1-го этапа с ключом = video_url
    enc2 = cryptojs_encrypt(enc1.encode('utf-8'), video_url.encode('utf-8'))

    # Вывод результатов
    print("GET запрос:")
    print(f"https://get-info.downsub.com/{token_get}")
    print("\nPOST запрос (curl):")
    post_json = json.dumps({"data": enc2})
    print(f"curl -X POST 'https://get.downsub.com/' -H 'Content-Type: application/json' -d '{post_json}'")

if __name__ == "__main__":
    main()

