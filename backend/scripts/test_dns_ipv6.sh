#!/bin/bash

HOST="db.ihvzayhlnvwfauvbgino.supabase.co"

echo "=========================================="
echo "DNS LOOKUP для IPv6 адресов"
echo "=========================================="
echo ""

echo "=== 1. nslookup для IPv6 (AAAA записи) ==="
echo "Команда: nslookup -type=AAAA $HOST"
echo ""
nslookup -type=AAAA $HOST

echo ""
echo "=== 2. nslookup с Google DNS (8.8.8.8) ==="
echo "Команда: nslookup -type=AAAA $HOST 8.8.8.8"
echo ""
nslookup -type=AAAA $HOST 8.8.8.8

echo ""
echo "=== 3. dig AAAA (кратко) ==="
echo "Команда: dig AAAA $HOST +short"
echo ""
dig AAAA $HOST +short

echo ""
echo "=== 4. dig AAAA (полная информация) ==="
echo "Команда: dig AAAA $HOST"
echo ""
dig AAAA $HOST | grep -A 10 "ANSWER SECTION"

echo ""
echo "=== 5. host команда (универсальный способ) ==="
echo "Команда: host $HOST"
echo ""
host $HOST

echo ""
echo "=== 6. Только IPv6 адреса через host ==="
echo "Команда: host -t AAAA $HOST"
echo ""
host -t AAAA $HOST

echo ""
echo "=========================================="
echo "СПРАВКА:"
echo "=========================================="
echo ""
echo "Типы DNS записей:"
echo "  • A     - IPv4 адреса"
echo "  • AAAA  - IPv6 адреса (4 раза больше чем A)"
echo "  • CNAME - алиасы"
echo ""
echo "Команды для lookup:"
echo "  • nslookup -type=AAAA <host>  - Windows/Mac/Linux"
echo "  • dig AAAA <host>             - Linux/Mac (детально)"
echo "  • host -t AAAA <host>         - Linux/Mac (просто)"
