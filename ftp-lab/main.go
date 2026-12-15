package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"

	"ftp-lab/client"
)

func main() {
	cli := client.New()
	reader := bufio.NewReader(os.Stdin)

	fmt.Println("FTP-клиент. Введите 'help' для списка команд или 'quit' для выхода.")

	for {
		fmt.Print("ftp> ")
		line, err := reader.ReadString('\n')
		if err != nil {
			// EOF или ошибка чтения — выходим.
			fmt.Println()
			break
		}

		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}

		fields := strings.Fields(line)
		cmd := strings.ToLower(fields[0])
		args := fields[1:]

		switch cmd {
		case "connect":
			handleConnect(cli, args)
		case "login":
			handleLogin(cli, args)
		case "list":
			handleList(cli)
		case "get":
			handleGet(cli, args)
		case "put":
			handlePut(cli, args)
		case "quit":
			if err := cli.Quit(); err != nil {
				fmt.Printf("Ошибка при закрытии соединения: %v\n", err)
			}
			fmt.Println("Соединение закрыто. Выход.")
			return
		case "help":
			printHelp()
		default:
			fmt.Println("Неизвестная команда. Доступны: connect, login, list, get, put, quit.")
		}
	}
}

func printHelp() {
	fmt.Println("Команды:")
	fmt.Println("  connect <host:port>          — подключиться к FTP-серверу")
	fmt.Println("  login <user> <pass>          — выполнить авторизацию")
	fmt.Println("  list                         — показать файлы в текущем каталоге")
	fmt.Println("  get <remote> [local]         — скачать файл с сервера")
	fmt.Println("  put <local> [remote]         — загрузить файл на сервер")
	fmt.Println("  quit                         — закрыть соединение и выйти")
}

func handleConnect(cli *client.Client, args []string) {
	if len(args) != 1 {
		fmt.Println("Использование: connect <host:port>")
		return
	}
	if err := cli.Connect(args[0]); err != nil {
		fmt.Println("Не удалось подключиться к серверу. Проверьте адрес и доступ к сети.")
		return
	}
	fmt.Printf("Подключено к %s\n", args[0])
}

func handleLogin(cli *client.Client, args []string) {
	if !cli.IsConnected() {
		fmt.Println("Нет соединения. Выполните connect <host:port>.")
		return
	}
	if len(args) != 2 {
		fmt.Println("Использование: login <user> <pass>")
		return
	}
	if err := cli.Login(args[0], args[1]); err != nil {
		fmt.Println("Ошибка авторизации. Проверьте логин и пароль.")
		return
	}
	fmt.Println("Авторизация успешна.")
}

func handleList(cli *client.Client) {
	if !cli.IsConnected() {
		fmt.Println("Нет соединения. Выполните connect <host:port>.")
		return
	}
	entries, err := cli.List()
	if err != nil {
		fmt.Println("Не удалось получить список файлов. Проверьте соединение и права доступа.")
		return
	}
	if len(entries) == 0 {
		fmt.Println("(каталог пуст)")
		return
	}
	fmt.Printf("%-30s %-10s %s\n", "Имя", "Тип", "Размер")
	fmt.Println(strings.Repeat("-", 55))
	for _, e := range entries {
		typ := "файл"
		if e.Type == 2 { // ftp.EntryTypeFolder == 2
			typ = "каталог"
		}
		fmt.Printf("%-30s %-10s %d\n", e.Name, typ, e.Size)
	}
}

func handleGet(cli *client.Client, args []string) {
	if !cli.IsConnected() {
		fmt.Println("Нет соединения. Выполните connect <host:port>.")
		return
	}
	if len(args) < 1 || len(args) > 2 {
		fmt.Println("Использование: get <remote> [local]")
		return
	}
	remote := args[0]
	local := remote
	if len(args) == 2 {
		local = args[1]
	}
	if err := cli.Get(remote, local); err != nil {
		fmt.Println("Не удалось скачать файл. Проверьте путь и права доступа.")
		return
	}
	fmt.Printf("Файл %s сохранён как %s\n", remote, local)
}

func handlePut(cli *client.Client, args []string) {
	if !cli.IsConnected() {
		fmt.Println("Нет соединения. Выполните connect <host:port>.")
		return
	}
	if len(args) < 1 || len(args) > 2 {
		fmt.Println("Использование: put <local> [remote]")
		return
	}
	local := args[0]
	remote := local
	if len(args) == 2 {
		remote = args[1]
	}

	// Проверим существование локального файла до обращения к серверу,
	// чтобы выдать понятное сообщение.
	if _, err := os.Stat(local); err != nil {
		fmt.Println("Локальный файл не найден. Проверьте путь.")
		return
	}

	if err := cli.Put(local, remote); err != nil {
		fmt.Println("Не удалось загрузить файл. Проверьте права записи на сервере.")
		return
	}
	fmt.Printf("Файл %s загружен как %s\n", local, remote)
}