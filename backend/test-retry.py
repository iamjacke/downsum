#!/usr/bin/env python3
"""
Тест для проверки работы скрипта с повторными попытками
"""

import subprocess
import sys
import json

def test_script():
    """Тестирует работу скрипта с разными параметрами"""
    
    # Тест 1: Базовый случай
    print("=== Тест 1: Базовый случай ===")
    try:
        result = subprocess.run(
            ["python3", "short-en-retry.py", "7Oi5h2RNa0Q"],
            capture_output=True,
            text=True,
            timeout=60
        )
        
        if result.returncode == 0:
            try:
                output = json.loads(result.stdout.strip())
                print(f"✅ Успешно: {output}")
            except json.JSONDecodeError:
                print(f"❌ Ошибка парсинга JSON: {result.stdout}")
        else:
            print(f"❌ Ошибка выполнения: {result.stderr}")
            
    except subprocess.TimeoutExpired:
        print("❌ Таймаут выполнения")
    except Exception as e:
        print(f"❌ Неожиданная ошибка: {e}")
    
    print()
    
    # Тест 2: С настройкой повторных попыток
    print("=== Тест 2: С настройкой повторных попыток ===")
    try:
        result = subprocess.run(
            ["python3", "short-en-retry.py", "7Oi5h2RNa0Q", "--retries", "2"],
            capture_output=True,
            text=True,
            timeout=60
        )
        
        if result.returncode == 0:
            try:
                output = json.loads(result.stdout.strip())
                print(f"✅ Успешно: {output}")
            except json.JSONDecodeError:
                print(f"❌ Ошибка парсинга JSON: {result.stdout}")
        else:
            print(f"❌ Ошибка выполнения: {result.stderr}")
            
    except subprocess.TimeoutExpired:
        print("❌ Таймаут выполнения")
    except Exception as e:
        print(f"❌ Неожиданная ошибка: {e}")
    
    print()
    
    # Тест 3: Проверка обработки ошибок
    print("=== Тест 3: Проверка обработки ошибок ===")
    try:
        result = subprocess.run(
            ["python3", "short-en-retry.py", "invalid_video_id"],
            capture_output=True,
            text=True,
            timeout=60
        )
        
        if result.returncode != 0:
            print(f"✅ Ошибка корректно обработана: {result.stderr}")
        else:
            print(f"❌ Ошибка не была обработана: {result.stdout}")
            
    except subprocess.TimeoutExpired:
        print("❌ Таймаут выполнения")
    except Exception as e:
        print(f"❌ Неожиданная ошибка: {e}")

if __name__ == "__main__":
    test_script()
