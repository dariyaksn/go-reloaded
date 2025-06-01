# Go Reloaded

Простой инструмент для автоматической обработки текста, написанный на Go.  
Программа читает текст из файла `.txt`, выполняет корректировки и форматирование по заданным правилам, а затем сохраняет результат в другой `.txt` файл.

---
## 📋 Что делает программа

- Заменяет `a` на `an` перед словами на гласную или `h`
- Преобразует числа с метками `(hex)` и `(bin)` в десятичные
- Меняет регистр слов: `(up)`, `(low)`, `(cap)` и с количеством (`(up, 2)` и т.п.)
- Исправляет пунктуацию: удаляет лишние пробелы, корректно обрабатывает кавычки `' '` и группы `...`, `!?`

---

## 🚀 Как запустить

Убедитесь, что у вас установлен Go (версия 1.18+).

1. Клонируйте репозиторий:  
   `git clone https://github.com/your-username/your-repo.git`  
   `cd your-repo/final_check`

2. Поместите входной текст в файл `sample.txt`.

3. Соберите и запустите:  
   `go run . sample.txt result.txt`

Результат будет записан в `result.txt`.

---

## 🧪 Пример

**input.txt:**

He added 1E (hex) files. And 101 (bin) folders.
Ready (up, 2)? let's go!
This is a unusual idea.
She said: ' hello '
**result.txt:**

He added 30 files. And 5 folders.
READY? let's go!
This is an unusual idea.
She said: 'hello' 

---

## 📂 Структура

go-reloaded/
├── go.mod
├── main.go # Точка входа
├── input.txt # Входной файл
├── result.txt # Файл с результатом
├── README.md
│
├── helpers/
│ └── regexes.go # Регулярные выражения
│
└── processor/
├── article.go # Замена "a" → "an"
├── converter.go # (hex), (bin)
├── cases.go # (up), (low), (cap)
├── punctuation.go # Знаки препинания
├── quotes.go # Кавычки
└── processor.go # Общая сборка

---

## ⚠️ Условия

- Только `.txt` файлы
- Входной файл должен существовать и быть в UTF-8
- Вход и выход — разные файлы

