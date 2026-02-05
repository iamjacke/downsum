#!/bin/bash

IPV6="2a05:d018:135e:164b:525:a607:a6ad:6c9d"
HOST="db.ihvzayhlnvwfauvbgino.supabase.co"

echo "=========================================="
echo "ДЕТАЛЬНАЯ ПРОВЕРКА IPv6"
echo "=========================================="
echo ""

echo "=== 1. Проверка IPv6 интерфейсов на вашем Mac ==="
ifconfig | grep -A 5 "inet6" | grep -v "fe80::" | grep -v "::1" | head -10
echo ""

echo "=== 2. Проверка IPv6 routing ==="
netstat -rn -f inet6 | grep "default" | head -5
echo ""

echo "=== 3. DNS lookup (должен вернуть IPv6) ==="
dig AAAA $HOST +short
echo ""

echo "=== 4. Telnet к IPv6 (если успешно - значит IPv6 работает!) ==="
timeout 5 bash -c "exec 3<>/dev/tcp/[${IPV6}]/5432 && echo 'SUCCESS: IPv6 connection established!' || echo 'FAILED: Cannot connect'" 2>&1
echo ""

echo "=== 5. Python проверка (через socket напрямую) ==="
python3 << 'PYEOF'
import socket
import sys

ipv6_addr = "2a05:d018:135e:164b:525:a607:a6ad:6c9d"
port = 5432

print(f"Попытка подключения к [{ipv6_addr}]:{port}...")

try:
    # Создаём IPv6 socket
    sock = socket.socket(socket.AF_INET6, socket.SOCK_STREAM)
    sock.settimeout(5)

    # Подключаемся
    sock.connect((ipv6_addr, port))

    print("✅ SUCCESS! IPv6 соединение установлено!")
    print(f"   Local address: {sock.getsockname()}")
    print(f"   Remote address: {sock.getpeername()}")

    sock.close()
    sys.exit(0)
except socket.timeout:
    print("❌ TIMEOUT: Не удалось подключиться за 5 секунд")
    sys.exit(1)
except Exception as e:
    print(f"❌ ERROR: {e}")
    sys.exit(1)
PYEOF

echo ""
echo "=== 6. Curl через IPv6 (проверка HTTP) ==="
curl -6 -v -m 5 "http://[${IPV6}]/" 2>&1 | head -10
echo ""

echo "=========================================="
echo "=== ИТОГИ ==="
echo "=========================================="
echo ""
echo "Если вы видите 'SUCCESS' в тесте 4 или 5 - значит IPv6 РАБОТАЕТ!"
echo "Если все тесты провалились - у вас НЕТ IPv6 connectivity"
