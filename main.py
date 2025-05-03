import subprocess
import sys
import json
from glamorous import Glamorous

def call_encrypt_post_token(url) -> str:
    # Assuming encrypt_post_token.py is in the same directory
    result = subprocess.run(['python3', 'encrypt_post_token.py', url], capture_output=True, text=True)
    return result.stdout.strip()

def execute_curl_request(url, token):
    headers = {'Content-Type': 'application/x-www-form-urlencoded'}
    data = call_encrypt_post_token(url)
    result = subprocess.run(
        ['curl', '-s', 'https://get.downsub.com/', '-H', 'Content-Type: application/x-www-form-urlencoded', '--data-raw', data],
        capture_output=True, text=True
    )
    try:
        data = json.loads(result.stdout)
        if data.get('state') == 0:
            print("Error: ", data.get('message', 'Unknown error'))
        else:
            glam = Glamorous()
            glam.print_json(data)
    except json.JSONDecodeError:
        print("Failed to parse JSON response.")

if __name__ == "__main__":
    if len(sys.argv) < 2:
        print("Usage: python main.py <URL>")
    else:
        url = sys.argv[1]
        print(f"Here is the content of {url}:\n")
        token = call_encrypt_post_token(url)
        execute_curl_request(url, token)
