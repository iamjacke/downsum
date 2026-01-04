#!/bin/bash

echo "=== Активные VPN/туннели на вашем Mac ==="
scutil --nc list

echo ""
echo "=== Процессы которые могут создавать туннели ==="
ps aux | grep -E "utun|vpn|warp|cloudflare|tunnel" | grep -v grep

echo ""
echo "=== Routing для IPv6 (кто создаёт default route) ==="
netstat -rn -f inet6 | grep default

echo ""
echo "=== Все utun интерфейсы ==="
ifconfig | grep -A 3 "^utun"
