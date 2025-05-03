import subprocess

def call_encrypt_post_token():
    # Assuming encrypt_post_token.py is in the same directory
    subprocess.run(['python3', 'encrypt_post_token.py'])

def execute_curl_request():
    # Replace '...' with the actual URL or parameters needed
    subprocess.run(['curl', 'https://get.downsub.com/...'])

if __name__ == "__main__":
    call_encrypt_post_token()
    #execute_curl_request()
