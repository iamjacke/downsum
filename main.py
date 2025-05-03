import subprocess
import sys
import json
import pprint
import requests

def call_encrypt_post_token(url) -> str:
    # Assuming encrypt_post_token.py is in the same directory
    result = subprocess.run(['python3', 'encrypt_post_token.py', url], capture_output=True, text=True)
    return result.stdout.strip()

def execute_curl_request(url, token):
    headers = {'Content-Type': 'application/x-www-form-urlencoded'}
    data = call_encrypt_post_token(url)
    payload = { "url": url, "data": data }
    response = requests.post('https://get.downsub.com', headers=headers, json=payload)
    print(payload)
    print(response)
    print(response.text)
    try:
        response_data = response.json()
        print(response.text)
        if response_data.get('state') == 0:
            print("Error: ", response_data.get('message', 'Unknown error'))
        else:
            pprint.pprint(response_data)
    except requests.JSONDecodeError:
        print("Failed to parse JSON response.")

if __name__ == "__main__":
    if len(sys.argv) < 2:
        print("Usage: python main.py <URL>")
    else:
        url = sys.argv[1]
        token = call_encrypt_post_token(url)
        print(token)
        execute_curl_request(url, token)
