import subprocess
import sys

def call_encrypt_post_token(url):
    # Assuming encrypt_post_token.py is in the same directory
    result = subprocess.run(['python3', 'encrypt_post_token.py', url], capture_output=True, text=True)
    return result.stdout.strip()

def execute_curl_request():
    # Replace '...' with the actual URL or parameters needed
    subprocess.run(['curl', 'https://get.downsub.com/...'])

if __name__ == "__main__":
    if len(sys.argv) < 2:
        print("Usage: python main.py <URL>")
    else:
        url = sys.argv[1]
        print(f"Here is the content of {url}:\n")
        token = call_encrypt_post_token(url)
        execute_curl_request(url, token)
