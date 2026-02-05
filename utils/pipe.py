import sys
import json
import base64
import subprocess
import os


DECRYPT_KEY = os.getenv("DOWNSUB_DECRYPT_KEY", "")


def log_section(title):
    print(f"\n[🔹] {title}")


def log_size(label, content):
    if isinstance(content, str):
        raw = content.encode()
    elif isinstance(content, bytes):
        raw = content
    else:
        raw = json.dumps(content, separators=(',', ':')).encode()
    print(f"🧩 {label}: {len(raw)} bytes")


def base64_decode_token(token):
    try:
        padded_token = token + "=" * (-len(token) % 4)
        decoded = base64.b64decode(padded_token)
        log_size("📦 BASE64 decoded", decoded)
        print(f"🔍 raw: {repr(decoded)}")
        json_obj = json.loads(decoded)
        log_size("🧾 JSON object", json_obj)
        return json_obj
    except Exception as e:
        print(f"❌ Error decoding base64 token: {e}")
        return None


def run_decode_ct(ct, iv, salt, password):
    try:
        result = subprocess.run(
            ["python", "decode_ct.py", ct, iv, salt, password],
            stdout=subprocess.PIPE,
            stderr=subprocess.PIPE,
            check=True,
            text=True
        )
        output = result.stdout.strip()
        if not output:
            print("❌ No output from decode_ct.py")
            return None

        last_line = output.splitlines()[-1]
        log_size("🔓 Decrypted result", last_line)
        if last_line.startswith('"') and last_line.endswith('"'):
            print(f"\n✅ Inner token:\n{last_line}")
            return last_line.strip('"')
        else:
            print(f"\n✅ Inner token:\n{last_line}")
            return last_line
    except subprocess.CalledProcessError as e:
        print(f"❌ Failed to run decode_ct.py:\n{e.stderr}")
        return None


def main():
    if len(sys.argv) != 3:
        print("Usage: python pipe.py <base64_token> <youtube_url>")
        return

    if not DECRYPT_KEY:
        print("❌ ERROR: DOWNSUB_DECRYPT_KEY environment variable is not set")
        return

    token_b64 = sys.argv[1]
    video_url = sys.argv[2]

    log_section("🚀 Starting two-step token decryption")
    print(f"base64 token length: {len(token_b64)} characters")
    log_size("🧪 Raw base64 token", token_b64)

    data = base64_decode_token(token_b64)
    if not data:
        return

    ct1 = data.get("ct")
    iv1 = data.get("iv")
    salt1 = data.get("s")
    print("\n🔎 Outer Token Fields:")
    log_size("ct1", ct1)
    log_size("iv1", iv1)
    log_size("s1", salt1)
    log_size("video_url", video_url)

    if not all([ct1, iv1, salt1]):
        print("❌ Missing fields in outer token")
        return

    print(f"\n[🔧] Running: decode_ct.py <ct> <iv> <s> <password>")
    print(f"      ct: {ct1}")
    print(f"      iv: {iv1}")
    print(f"      s : {salt1}")
    print(f"      pwd: {video_url}")

    inner_token = run_decode_ct(ct1, iv1, salt1, video_url)
    if not inner_token:
        return

    log_section("2️⃣ INNER DECRYPTION")

    data2 = base64_decode_token(inner_token)
    if not data2:
        print("❌ Failed to parse inner token")
        return

    ct2 = data2.get("ct")
    iv2 = data2.get("iv")
    salt2 = data2.get("s")
    print("\n🔎 Inner Token Fields:")
    log_size("ct2", ct2)
    log_size("iv2", iv2)
    log_size("s2", salt2)

    if not all([ct2, iv2, salt2]):
        print("❌ Missing fields in inner token")
        return

    print(f"\n[🔧] Running: decode_ct.py <ct> <iv> <s> <password>")
    print(f"      ct: {ct2}")
    print(f"      iv: {iv2}")
    print(f"      s : {salt2}")
    print(f"      pwd: {DECRYPT_KEY}")

    final = run_decode_ct(ct2, iv2, salt2, DECRYPT_KEY)
    if final:
        log_section("🎉 Final result")
        print(f"🔗 {final}")


if __name__ == "__main__":
    main()
