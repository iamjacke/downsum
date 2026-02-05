#!/bin/bash

cat << 'EOF'
========================================
СПРАВОЧНИК: DNS LOOKUP для IPv6
========================================

ТИПЫ DNS ЗАПИСЕЙ:
  • A     → IPv4 адреса (32 бита)
  • AAAA  → IPv6 адреса (128 бит, в 4 раза больше!)
  • CNAME → Алиасы

КОМАНДЫ:

1. nslookup (Windows/Mac/Linux)

   Синтаксис:
     nslookup -type=AAAA <hostname> [dns-server]

   Примеры:
     nslookup -type=AAAA google.com
     nslookup -type=AAAA google.com 8.8.8.8
     nslookup -type=A google.com              # для IPv4

2. dig (Linux/Mac, детальная информация)

   Синтаксис:
     dig [@dns-server] AAAA <hostname> [+short]

   Примеры:
     dig AAAA google.com
     dig @8.8.8.8 AAAA google.com
     dig @8.8.8.8 AAAA google.com +short      # только IP
     dig A google.com                         # для IPv4

3. host (Linux/Mac, простой вывод)

   Синтаксис:
     host [-t AAAA] <hostname> [dns-server]

   Примеры:
     host google.com
     host -t AAAA google.com
     host google.com 8.8.8.8

ПОПУЛЯРНЫЕ DNS СЕРВЕРЫ:
  • 8.8.8.8       → Google DNS
  • 1.1.1.1       → Cloudflare DNS
  • 208.67.222.222 → OpenDNS

ПОЧЕМУ УКАЗЫВАТЬ DNS СЕРВЕР?
  Ваш локальный DNS (::1) может быть сломан или медленным.
  Указание 8.8.8.8 гарантирует работу lookup.

========================================
EOF

echo ""
echo "ПРИМЕРЫ В ДЕЙСТВИИ:"
echo ""

echo "1. nslookup -type=AAAA db.ihvzayhlnvwfauvbgino.supabase.co 8.8.8.8"
nslookup -type=AAAA db.ihvzayhlnvwfauvbgino.supabase.co 8.8.8.8 2>&1 | grep "AAAA address"

echo ""
echo "2. dig @8.8.8.8 AAAA db.ihvzayhlnvwfauvbgino.supabase.co +short"
dig @8.8.8.8 AAAA db.ihvzayhlnvwfauvbgino.supabase.co +short

echo ""
echo "3. host db.ihvzayhlnvwfauvbgino.supabase.co 8.8.8.8"
host db.ihvzayhlnvwfauvbgino.supabase.co 8.8.8.8 2>&1 | grep "IPv6 address"
