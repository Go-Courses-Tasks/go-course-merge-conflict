# go-course-merge-conflict

Учебный пример для демонстрации конфликтов при слиянии веток в Git.

## Сценарий

Двое разработчиков работают над функцией подсчёта итоговой суммы заказа.
Каждый делает свою ветку и правит одно и то же место в коде.
При попытке слить обе ветки возникает конфликт.

```
main           A
               |
feature/discount   B  (Даша добавила скидку 10%)
feature/tax        C  (Вася добавил НДС 20%)
```

---

## Шаг 1 — Смотрим начальное состояние

```bash
git log --oneline --all --graph
go run main.go
```

---

## Шаг 2 — Даша сделала свою ветку: feature/discount

```bash
git checkout feature/discount
git log --oneline
go run main.go   # Итого уже со скидкой
```

---

## Шаг 3 — Вася сделал свою ветку: feature/tax

```bash
git checkout feature/tax
go run main.go   # Итого уже с НДС
```

---

## Шаг 4 — Сливаем ветку Даши в main (успешно)

```bash
git checkout main
git merge feature/discount
go run main.go   # работает — скидка применена
```

---

## Шаг 5 — Пытаемся слить ветку Васи → КОНФЛИКТ

```bash
git merge feature/tax
# CONFLICT (content): Merge conflict in main.go
# Automatic merge failed; fix conflicts and then commit the result.
```

Открой `main.go` и найди маркеры конфликта:

```
<<<<<<< HEAD
	return float64(o.Quantity) * o.Price * 0.90  // скидка 10%
=======
	return float64(o.Quantity) * o.Price * 1.20  // НДС 20%
>>>>>>> feature/tax
```

---

## Шаг 6 — Разрешаем конфликт вручную

Нужно объединить обе правки: цена со скидкой И с НДС.
Убираем маркеры, оставляем нужный код:

```go
return float64(o.Quantity) * o.Price * 0.90 * 1.20
```

Затем:

```bash
git add main.go
git commit -m "merge: применить скидку и НДС"
go run main.go   # итоговая цена с обоими коэффициентами
```

---

## Полезные команды при работе с конфликтами

```bash
git status                  # покажет файлы с конфликтами (both modified)
git diff                    # покажет маркеры конфликтов
git merge --abort           # передумал — отменить слияние полностью
git log --oneline --graph   # история с ветками
```
