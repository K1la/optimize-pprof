# 🚀 Go Service Optimization Project

Этот проект демонстрирует процесс оптимизации HTTP API сервиса на Go с использованием профилирования и бенчмарков. Проект создан для изучения инструментов оптимизации производительности в Go.

## 📋 Содержание

- [Описание проекта](#описание-проекта)
- [API Endpoints](#api-endpoints)
- [Быстрый старт](#быстрый-старт)
- [Пошаговое руководство](#пошаговое-руководство)
- [Профилирование](#профилирование)
- [Бенчмарки](#бенчмарки)
- [Нагрузочное тестирование](#нагрузочное-тестирование)
- [Анализ производительности](#анализ-производительности)
- [Оптимизация](#оптимизация)
- [Результаты](#результаты)

## 🎯 Описание проекта

Проект содержит простой HTTP API сервис с четырьмя эндпоинтами, специально разработанными для демонстрации различных аспектов оптимизации:

- **CPU-интенсивные операции** (`/heavy`)
- **Выделение памяти** (`/alloc`, `/items`)
- **Простые вычисления** (`/add`)
- **Профилирование** (pprof на порту 6060)

## 🔗 API Endpoints

| Endpoint | Описание | Назначение |
|----------|----------|------------|
| `GET /add?a=1&b=2` | Простое сложение чисел | Базовый эндпоинт для сравнения |
| `GET /items` | Возвращает JSON массив из 1000 элементов | Тестирование аллокаций памяти |
| `GET /heavy` | CPU-интенсивные вычисления (200k итераций) | Профилирование CPU |
| `GET /alloc` | Выделяет 500KB памяти на 500ms | Профилирование heap |
| `http://localhost:6060/debug/pprof/` | pprof интерфейс | Профилирование и отладка |


## 📝 Полезные команды

```bash
# Все команды Makefile
make run          # Запуск сервера
make build        # Сборка
make test         # Тесты
make bench        # Бенчмарки
make cpu-profile  # CPU профиль
make mem-profile  # Heap профиль
make trace        # Trace анализ
make load         # Нагрузочное тестирование
make clean        # Очистка
```



## 🚀 Быстрый старт

### 1. Запуск сервера
```bash
# Простой запуск
go run ./cmd/server

# Или через Makefile
make run

# Сборка и запуск
make build
./bin/server
```

### 2. Тестирование API
```bash
# Тест сложения
curl "http://localhost:8080/add?a=5&b=3"

# Тест items (первые 200 символов)
curl "http://localhost:8080/items" | head -c 200

# Тест CPU-интенсивной операции
curl "http://localhost:8080/heavy"

# Тест выделения памяти
curl "http://localhost:8080/alloc"
```

### 3. Проверка pprof
Откройте в браузере: http://localhost:6060/debug/pprof/

## 📚 Пошаговое руководство

### Шаг 1: Базовые измерения
```bash
# 1. Запустите сервер
go run ./cmd/server

# 2. Запустите бенчмарки для получения baseline
go test ./internal/handler -bench . -run none -benchmem -count 3 > before.txt

# 3. Посмотрите результаты
cat before.txt
```

**Ожидаемые результаты:**
```
BenchmarkAdd-6     207423    5036 ns/op    8078 B/op    38 allocs/op
BenchmarkHeavy-6   589       2002706 ns/op 7647 B/op    34 allocs/op
```

### Шаг 2: Профилирование CPU
```bash
# 1. Создайте нагрузку на /heavy эндпоинт
go run ./tools/loadgen -q 5 -d 10s -url http://localhost:8080/heavy

# 2. В другом терминале создайте CPU профиль
make cpu-profile
# Или вручную:
curl -o cpu.prof "http://localhost:6060/debug/pprof/profile?seconds=30"
go tool pprof -http=:8081 cpu.prof
```

### Шаг 3: Профилирование памяти
```bash
# 1. Создайте нагрузку на /items эндпоинт
go run ./tools/loadgen -q 3 -d 5s -url http://localhost:8080/items

# 2. Создайте heap профиль
make mem-profile
# Или вручную:
curl -o heap.prof "http://localhost:6060/debug/pprof/heap"
go tool pprof -http=:8082 heap.prof
```

### Шаг 4: Trace анализ
```bash
# 1. Создайте trace файл
make trace
# Или вручную:
curl -o trace.out "http://localhost:6060/debug/pprof/trace?seconds=10"
go tool trace trace.out
```

## 🔍 Профилирование

### CPU Профилирование
```bash
# Создание профиля (30 секунд)
make cpu-profile

# Анализ в терминале
go tool pprof -top cpu.prof
go tool pprof -list Heavy cpu.prof
go tool pprof -web cpu.prof
```

### Heap Профилирование
```bash
# Создание профиля
make mem-profile

# Анализ аллокаций
go tool pprof -top heap.prof
go tool pprof -alloc_space heap.prof
go tool pprof -web heap.prof
```

### Goroutine Профилирование
```bash
# Просмотр горутин
curl "http://localhost:6060/debug/pprof/goroutine?debug=1"
```

## 📊 Бенчмарки

### Запуск бенчмарков
```bash
# Базовые бенчмарки
make bench

# С подробной информацией
go test ./internal/handler -bench . -run none -benchmem -v -count 5
```

### Сравнение результатов
```bash
# Сохраните baseline
go test ./internal/handler -bench . -run none -benchmem > before.txt

# После оптимизации
go test ./internal/handler -bench . -run none -benchmem > after.txt

# Сравните результаты
make benchstat
# Или вручную:
benchstat before.txt after.txt
```

## ⚡ Нагрузочное тестирование

### Генератор нагрузки
```bash
# Тест /heavy эндпоинта
go run ./tools/loadgen -q 10 -d 30s -url http://localhost:8080/heavy

# Тест /items эндпоинта
go run ./tools/loadgen -q 5 -d 15s -url http://localhost:8080/items

# Тест /alloc эндпоинта
go run ./tools/loadgen -q 3 -d 10s -url http://localhost:8080/alloc
```

**Параметры:**
- `-q` - количество одновременных запросов (goroutines)
- `-d` - длительность теста
- `-url` - URL для тестирования

## 📈 Анализ производительности

### Что смотреть в профилях

**CPU профиль:**
- Функции, потребляющие больше всего CPU времени
- Горячие пути в коде
- Эффективность алгоритмов

**Heap профиль:**
- Количество аллокаций памяти
- Размер выделяемой памяти
- Утечки памяти

**Trace:**
- Взаимодействие горутин
- Блокировки и ожидания
- Планировщик Go

### Типичные проблемы

1. **Много аллокаций** - используйте пулы объектов, переиспользуйте буферы
2. **Медленные алгоритмы** - оптимизируйте алгоритмы, используйте кэширование
3. **Блокировки** - минимизируйте критические секции
4. **Неэффективная сериализация** - используйте более быстрые библиотеки

## 🛠 Оптимизация

### Примеры оптимизаций

#### 1. Оптимизация `/items` эндпоинта
**Проблема:** Много аллокаций при создании JSON
```go
// До оптимизации
items := make([]map[string]interface{}, 0, n)
for i := 0; i < n; i++ {
    items = append(items, map[string]interface{}{
        "id": i,
        "name": fmt.Sprintf("item-%d", i),
        "qty": rand.Intn(1000),
    })
}
```

**Решение:** Использование структур вместо map
```go
// После оптимизации
type Item struct {
    ID   int    `json:"id"`
    Name string `json:"name"`
    Qty  int    `json:"qty"`
}
items := make([]Item, n)
for i := 0; i < n; i++ {
    items[i] = Item{
        ID:   i,
        Name: fmt.Sprintf("item-%d", i),
        Qty:  rand.Intn(1000),
    }
}
```

#### 2. Оптимизация `/heavy` эндпоинта
**Проблема:** Повторные вычисления
```go
// До оптимизации
for i := 0; i < work; i++ {
    x := math.Sin(float64(i)) * math.Sqrt(float64(i)+1)
    sum += x
}
```

**Решение:** Кэширование результатов
```go
// После оптимизации
var cache = make(map[int]float64)
for i := 0; i < work; i++ {
    if val, exists := cache[i]; exists {
        sum += val
    } else {
        x := math.Sin(float64(i)) * math.Sqrt(float64(i)+1)
        cache[i] = x
        sum += x
    }
}
```

### Workflow оптимизации

1. **Измерьте baseline**
   ```bash
   go test ./internal/handler -bench . -run none -benchmem > before.txt
   ```

2. **Проанализируйте профили**
   ```bash
   make cpu-profile
   make mem-profile
   ```

3. **Оптимизируйте код**

4. **Измерьте улучшения**
   ```bash
   go test ./internal/handler -bench . -run none -benchmem > after.txt
   make benchstat
   ```

5. **Зафиксируйте изменения**
   ```bash
   git add .
   git commit -m "Optimize /items endpoint: reduce allocations by 60%"
   ```

## 📊 Результаты

### Ожидаемые улучшения

| Эндпоинт | Метрика | До | После | Улучшение |
|----------|---------|----|----|-----------|
| `/items` | allocs/op | 38 | 15 | 60% |
| `/items` | B/op | 8078 | 3200 | 60% |
| `/heavy` | ns/op | 2000000 | 500000 | 75% |
| `/add` | ns/op | 5000 | 2000 | 60% |

### Команды для проверки

```bash
# Полный цикл тестирования
make clean
make build
make bench > before.txt
# ... оптимизации ...
make bench > after.txt
make benchstat
```


