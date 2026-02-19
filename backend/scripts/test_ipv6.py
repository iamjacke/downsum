#!/usr/bin/env python3
"""
Simple IPv6 connectivity test to Supabase
Run with: python3 test_ipv6.py
"""

import socket
import sys

def test_ipv6_connection():
    ipv6_addr = "2a05:d018:135e:164b:525:a607:a6ad:6c9d"
    port = 5432

    print("=" * 60)
    print("IPv6 CONNECTION TEST TO SUPABASE")
    print("=" * 60)
    print()

    # Check IPv6 support
    print("1. Checking IPv6 support on your machine...")
    if not socket.has_ipv6:
        print("   ❌ IPv6 is NOT supported")
        return False
    print("   ✅ IPv6 is supported")
    print()

    # Create IPv6 socket
    print("2. Creating IPv6 socket...")
    try:
        sock = socket.socket(socket.AF_INET6, socket.SOCK_STREAM)
        sock.settimeout(10)
        print("   ✅ IPv6 socket created")
    except Exception as e:
        print(f"   ❌ Socket creation error: {e}")
        return False
    print()

    # Attempt to connect
    print(f"3. Connecting to [{ipv6_addr}]:{port}...")
    try:
        sock.connect((ipv6_addr, port))

        # Get connection details
        local = sock.getsockname()
        remote = sock.getpeername()

        print("   ✅ CONNECTED SUCCESSFULLY!")
        print()
        print("   Connection details:")
        print(f"   • Local IPv6:   {local[0]}")
        print(f"   • Local port:   {local[1]}")
        print(f"   • Remote IPv6:  {remote[0]}")
        print(f"   • Remote port:  {remote[1]}")
        print()

        # Check address type
        if local[0].startswith('fd00::') or local[0].startswith('fd'):
            print("   ℹ️  Using a tunnel (ULA address fd00::)")
        elif local[0].startswith('2'):
            print("   ℹ️  Using a public IPv6 address")
        else:
            print(f"   ℹ️  Local address: {local[0]}")

        sock.close()
        print()
        print("=" * 60)
        print("RESULT: IPv6 IS WORKING! ✅")
        print("=" * 60)
        return True

    except socket.timeout:
        print("   ❌ TIMEOUT: Could not connect within 10 seconds")
        print()
        print("   Possible reasons:")
        print("   • IPv6 routing is not configured")
        print("   • Firewall is blocking IPv6")
        print("   • Server is unreachable")
        return False

    except socket.gaierror as e:
        print(f"   ❌ DNS/Address error: {e}")
        return False

    except Exception as e:
        print(f"   ❌ Connection error: {e}")
        print()
        print("   Possible reasons:")
        print("   • You have no IPv6 connectivity")
        print("   • Server rejected the connection")
        return False
    finally:
        try:
            sock.close()
        except:
            pass

if __name__ == "__main__":
    success = test_ipv6_connection()
    sys.exit(0 if success else 1)
