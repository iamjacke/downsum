#!/usr/bin/env python3
"""
Простой тест IPv6 connectivity к Supabase
Запустите: python3 test_ipv6.py
"""

import socket
import sys

def test_ipv6_connection():
    ipv6_addr = "2a05:d018:135e:164b:525:a607:a6ad:6c9d"
    port = 5432

    print("=" * 60)
    print("ТЕСТ IPv6 ПОДКЛЮЧЕНИЯ К SUPABASE")
    print("=" * 60)
    print()

    # Проверяем поддержку IPv6
    print("1. Проверка поддержки IPv6 на вашем Mac...")
    if not socket.has_ipv6:
        print("   ❌ IPv6 НЕ поддерживается")
        return False
    print("   ✅ IPv6 поддерживается")
    print()

    # Создаём IPv6 socket
    print("2. Создание IPv6 socket...")
    try:
        sock = socket.socket(socket.AF_INET6, socket.SOCK_STREAM)
        sock.settimeout(10)
        print("   ✅ IPv6 socket создан")
    except Exception as e:
        print(f"   ❌ Ошибка создания socket: {e}")
        return False
    print()

    # Пытаемся подключиться
    print(f"3. Подключение к [{ipv6_addr}]:{port}...")
    try:
        sock.connect((ipv6_addr, port))

        # Получаем информацию о соединении
        local = sock.getsockname()
        remote = sock.getpeername()

        print("   ✅ УСПЕШНО ПОДКЛЮЧЕНО!")
        print()
        print("   Детали соединения:")
        print(f"   • Локальный IPv6:  {local[0]}")
        print(f"   • Локальный порт:  {local[1]}")
        print(f"   • Удалённый IPv6:  {remote[0]}")
        print(f"   • Удалённый порт:  {remote[1]}")
        print()

        # Проверяем тип адреса
        if local[0].startswith('fd00::') or local[0].startswith('fd'):
            print("   ℹ️  Используется туннель (ULA адрес fd00::)")
        elif local[0].startswith('2'):
            print("   ℹ️  Используется публичный IPv6")
        else:
            print(f"   ℹ️  Локальный адрес: {local[0]}")

        sock.close()
        print()
        print("=" * 60)
        print("РЕЗУЛЬТАТ: IPv6 РАБОТАЕТ! ✅")
        print("=" * 60)
        return True

    except socket.timeout:
        print("   ❌ TIMEOUT: Не удалось подключиться за 10 секунд")
        print()
        print("   Возможные причины:")
        print("   • IPv6 routing не настроен")
        print("   • Firewall блокирует IPv6")
        print("   • Сервер недоступен")
        return False

    except socket.gaierror as e:
        print(f"   ❌ DNS/Address ошибка: {e}")
        return False

    except Exception as e:
        print(f"   ❌ Ошибка подключения: {e}")
        print()
        print("   Возможные причины:")
        print("   • У вас нет IPv6 connectivity")
        print("   • Сервер отклонил подключение")
        return False
    finally:
        try:
            sock.close()
        except:
            pass

if __name__ == "__main__":
    success = test_ipv6_connection()
    sys.exit(0 if success else 1)
