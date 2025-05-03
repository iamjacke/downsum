import sys
import json
import base64
import difflib
import subprocess

def log_section(title):
    print(f"\n[🔹] {title}")

def base64_decode_token(token):
    try:
        padded_token = token + "=" * (-len(token) % 4)
        decoded = base64.b64decode(padded_token)
        print(f"[1️⃣  BASE64 DECODE]")
        print(f"🔍 Decoded length: {len(decoded)} bytes")
        parsed = json.loads(decoded)
        return parsed, decoded
    except Exception as e:
        print(f"❌ Error decoding base64 token: {e}")
        return None, None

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
        last_line = output.splitlines()[-1]
        return last_line.strip('"') if last_line.startswith('"') else last_line
    except subprocess.CalledProcessError as e:
        print(f"❌ decode_ct.py failed: {e.stderr}")
        return None

def compare_tokens(tok1, tok2):
    print("\n🔍 Comparing two tokens (outer layer)...")

    d1, raw1 = base64_decode_token(tok1)
    d2, raw2 = base64_decode_token(tok2)
    if not all([d1, d2]):
        return

    print(f"\nByte-length: token1 = {len(raw1)}, token2 = {len(raw2)}")
    print(f"ct length: {len(d1.get('ct', ''))} vs {len(d2.get('ct', ''))}")
    print(f"iv: {d1.get('iv')} vs {d2.get('iv')}")
    print(f"s:  {d1.get('s')}  vs {d2.get('s')}")

    print("\n[Diff of ct fields (first 256 chars)]")
    ct1 = d1.get("ct", "")[:256]
    ct2 = d2.get("ct", "")[:256]
    diff = list(difflib.unified_diff(ct1.splitlines(), ct2.splitlines(), fromfile="token1_ct", tofile="token2_ct", lineterm=""))
    for line in diff:
        print(line)

    print("\n[Optionally run inner decrypt to compare final result if video URL is known.]")

def main():
    if len(sys.argv) != 3:
        print("Usage: python pipe_compare.py <token1> <token2>")
        return
    token1 = sys.argv[1]
    token2 = sys.argv[2]
    compare_tokens(token1, token2)

if __name__ == "__main__":
    main()
