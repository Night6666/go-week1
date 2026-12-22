package main

import (
	"fmt"
	"strings"
)

// Структура задачи Папича
type Task struct {
	ID    int
	Title string
	Done  bool
}

// Добавление новой задачи
func addTask(tasks []Task, title string) []Task {
	newID := 1

	for _, task := range tasks {
		if task.ID >= newID {
			newID = task.ID + 1
		}
	}

	newTask := Task{
		ID:    newID,
		Title: title,
		Done:  false,
	}

	tasks = append(tasks, newTask)

	return tasks
}

// Вывод всех задач
func printTasks(tasks []Task) {
	fmt.Println("\n========== СПИСОК ДЕЛ ПАПИЧА ==========")

	if len(tasks) == 0 {
		fmt.Println("У Папича пока нет дел.")
		return
	}

	for _, task := range tasks {
		status := "В процессе"

		if task.Done {
			status = "Выполнено"
		}

		fmt.Printf(
			"[%d] %s | Статус: %s\n",
			task.ID,
			task.Title,
			status,
		)
	}
}

// Завершение задачи по ID
func completeTask(tasks []Task, id int) error {
	for i := range tasks {
		if tasks[i].ID == id {
			if tasks[i].Done {
				fmt.Println("Эта миссия уже выполнена!")
				return nil
			}

			tasks[i].Done = true
			fmt.Println("Папич выполнил миссию!")
			return nil
		}
	}

	return fmt.Errorf("задача с ID %d не найдена", id)
}

// Подсчёт незавершённых задач
func countUndone(tasks []Task) int {
	count := 0

	for _, task := range tasks {
		if !task.Done {
			count++
		}
	}

	return count
}

// Поиск задач по части названия
func searchTasks(tasks []Task, query string) {
	fmt.Println("\n========== РЕЗУЛЬТАТЫ ПОИСКА ==========")

	found := false

	for _, task := range tasks {
		if strings.Contains(
			strings.ToLower(task.Title),
			strings.ToLower(query),
		) {
			fmt.Printf("[%d] %s\n", task.ID, task.Title)
			found = true
		}
	}

	if !found {
		fmt.Println("Ничего не найдено.")
	}
}

func main() {
	var tasks []Task

	fmt.Println("===================================")
	fmt.Println("       ПАПИЧ: СПИСОК МИССИЙ")
	fmt.Println("===================================")

	// Добавляем задачи
	tasks = addTask(tasks, "Зайти в Dota 2")
	tasks = addTask(tasks, "Выиграть 10 каток подряд")
	tasks = addTask(tasks, "Провести легендарный стрим")
	tasks = addTask(tasks, "Разобраться с тиммейтами")
	tasks = addTask(tasks, "Заказать вкусную еду")

	// Показываем все задачи
	printTasks(tasks)

	// Завершаем одну задачу
	fmt.Println("\n========== ЗАВЕРШЕНИЕ МИССИИ ==========")

	err := completeTask(tasks, 1)
	if err != nil {
		fmt.Println("Ошибка:", err)
	}

	// Показываем список после изменения
	printTasks(tasks)

	// Считаем незавершённые задачи
	fmt.Println("\n========== СТАТИСТИКА ==========")
	fmt.Println("Незавершённых задач:", countUndone(tasks))

	// Проверяем повторное завершение
	fmt.Println("\n========== ПОВТОРНОЕ ЗАВЕРШЕНИЕ ==========")

	err = completeTask(tasks, 1)
	if err != nil {
		fmt.Println("Ошибка:", err)
	}

	// Проверяем неизвестный ID
	fmt.Println("\n========== ПРОВЕРКА ОШИБКИ ==========")

	err = completeTask(tasks, 99)
	if err != nil {
		fmt.Println("Ошибка:", err)
	}

	// Ищем задачи по названию
	searchTasks(tasks, "Dota")

	// Итоговый список
	printTasks(tasks)

	fmt.Println("\nНезавершённых задач:", countUndone(tasks))
}
