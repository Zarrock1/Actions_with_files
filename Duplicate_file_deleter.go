package main

import (
	"bufio"
	"crypto/sha256"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"strings"
)

func main() {
	input := bufio.NewReader(os.Stdin)
	fmt.Println("=== УДАЛЕНИЕ ПОДТВЕРЖДЁННЫХ ДУБЛИКАТОВ ===")
	fmt.Println()

	// Если путь передан как аргумент
	var folderPath string
	if len(os.Args) > 1 {
		folderPath = os.Args[1]
		fmt.Printf("Путь из аргумента: %s\n", folderPath)
	} else {
		// Запрашиваем путь
		fmt.Print("Введите путь к папке: ")
		folderPath, _ = input.ReadString('\n')
	}

	// Убираем лишние пробелы
	folderPath = strings.TrimSpace(folderPath)

	if folderPath == "" {
		fmt.Println("Ошибка: путь не указан")
		fmt.Println("Использование:")
		fmt.Println("  1. Перетащите папку на программу")
		fmt.Println("  2. Или запустите: program.exe \"C:\\Папка\\с пробелами\"")
		return
	}

	// Если путь в кавычках, убираем их
	if len(folderPath) >= 2 && strings.HasPrefix(folderPath, "\"") && strings.HasSuffix(folderPath, "\"") {
		folderPath = folderPath[1 : len(folderPath)-1]
	}

	// Получаем абсолютный путь
	absPath, err := filepath.Abs(folderPath)
	if err != nil {
		fmt.Printf("Ошибка обработки пути: %v\n", err)
		return
	}

	// Проверяем существование папки
	info, err := os.Stat(absPath)
	if err != nil {
		fmt.Printf("Ошибка: %v\n", err)
		fmt.Printf("Путь: %s\n", absPath)
		return
	}

	if !info.IsDir() {
		fmt.Printf("Ошибка: %s не является папкой\n", absPath)
		return
	}

	fmt.Printf("\n✅ Найдена папка: %s\n", absPath)

	// Подтверждение
	fmt.Print("\n⚠️  Удалить только копии с (1), (2) и т.д., совпадающие с оригиналом? (y/N): ")

	confirm, _ := input.ReadString('\n')
	confirm = strings.TrimSpace(strings.ToLower(confirm))

	if confirm != "y" && confirm != "yes" && confirm != "д" && confirm != "да" {
		fmt.Println("❌ Отменено")
		return
	}

	fmt.Println("\n🔍 Начинаю сканирование и удаление...")
	fmt.Println("══════════════════════════════════════════")

	deletedCount := deleteFiles(absPath)

	fmt.Println("══════════════════════════════════════════")
	fmt.Printf("✅ Готово! Удалено файлов: %d\n", deletedCount)

	// Ждем нажатия Enter перед выходом
	fmt.Print("\nНажмите Enter для выхода...")
	input.ReadString('\n')
}

func deleteFiles(folderPath string) int {
	pattern := regexp.MustCompile(`\s*\(\d+\)$`)
	deletedCount := 0

	err := filepath.WalkDir(folderPath, func(path string, entry os.DirEntry, walkErr error) error {
		if walkErr != nil {
			fmt.Printf("⚠️  Ошибка сканирования %s: %v\n", path, walkErr)
			return nil
		}
		if !entry.Type().IsRegular() {
			return nil
		}

		filename := entry.Name()
		extension := filepath.Ext(filename)
		stem := strings.TrimSuffix(filename, extension)
		originalStem := pattern.ReplaceAllString(stem, "")
		if originalStem == "" || originalStem == stem {
			return nil
		}
		originalPath := filepath.Join(filepath.Dir(path), originalStem+extension)

		matches, err := identicalFiles(path, originalPath)
		if err != nil {
			fmt.Printf("⚠️  Сохранён %s: %v\n", path, err)
			return nil
		}
		if !matches {
			return nil
		}
		if err := os.Remove(path); err != nil {
			fmt.Printf("❌ Ошибка удаления %s: %v\n", path, err)
			return nil
		}
		fmt.Printf("✅ Удалён дубликат: %s\n", path)
		deletedCount++
		return nil
	})
	if err != nil {
		fmt.Printf("⚠️  Ошибка сканирования: %v\n", err)
	}
	return deletedCount
}

func identicalFiles(duplicate, original string) (bool, error) {
	duplicateInfo, err := os.Lstat(duplicate)
	if err != nil {
		return false, err
	}
	originalInfo, err := os.Lstat(original)
	if os.IsNotExist(err) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	if !duplicateInfo.Mode().IsRegular() || !originalInfo.Mode().IsRegular() || duplicateInfo.Size() != originalInfo.Size() {
		return false, nil
	}

	duplicateHash, err := fingerprint(duplicate)
	if err != nil {
		return false, err
	}
	originalHash, err := fingerprint(original)
	if err != nil {
		return false, err
	}
	if duplicateHash != originalHash {
		return false, nil
	}
	return fileStillMatches(duplicate, duplicateInfo) && fileStillMatches(original, originalInfo), nil
}

func fingerprint(path string) (string, error) {
	file, err := os.Open(path)
	if err != nil {
		return "", err
	}
	defer file.Close()

	hash := sha256.New()
	if _, err := io.Copy(hash, file); err != nil {
		return "", err
	}
	return string(hash.Sum(nil)), nil
}

func fileStillMatches(path string, previous os.FileInfo) bool {
	current, err := os.Lstat(path)
	return err == nil && os.SameFile(previous, current) &&
		previous.Size() == current.Size() && previous.ModTime().Equal(current.ModTime())
}
