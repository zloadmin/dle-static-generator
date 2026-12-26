package commandExecutor

import (
	"errors"
	"fmt"
	"sync"
)

type CommandExecutor struct {
	Workers int
}

func New(workers int) *CommandExecutor {
	return &CommandExecutor{
		Workers: workers,
	}
}

func (e *CommandExecutor) Execute(commands []string) error {
	if e.Workers < 1 {
		return fmt.Errorf("workers must be greater than 0")
	}

	jobs := make(chan string)
	errChan := make(chan error, len(commands))

	var wg sync.WaitGroup

	// Создаём workers.
	for i := 0; i < e.Workers; i++ {
		wg.Add(1)

		go func() {
			defer wg.Done()

			// Получаем команды из канала.
			for command := range jobs {
				if err := executeCommand(command); err != nil {
					errChan <- fmt.Errorf("command %q: %w", command, err)
				}
			}
		}()
	}

	// Передаём команды workers.
	for _, command := range commands {
		jobs <- command
	}

	// Сообщаем workers, что новых команд больше не будет.
	close(jobs)

	// Ожидаем завершения всех workers.
	wg.Wait()

	// Закрываем канал ошибок.
	close(errChan)

	// Собираем ошибки.
	var result []error

	for err := range errChan {
		result = append(result, err)
	}

	return errors.Join(result...)
}

func executeCommand(command string) error {
	// TODO: Здесь реализация выполнения команды.
	//fmt.Println(command)

	return nil
}
