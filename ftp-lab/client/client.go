package client

import (
	"fmt"
	"io"
	"os"
	"time"
	"github.com/jlaffaye/ftp"
)

// Client - обёртка над FTP-соединением.
type Client struct {
	conn *ftp.ServerConn
}

// New создаёт новый клиент (без подключения).
func New() *Client {
	return &Client{}
}

// IsConnected сообщает, установлено ли соединение.
func (c *Client) IsConnected() bool {
	return c.conn != nil
}

// Connect подключается к FTP-серверу по адресу host:port.
// Используется пассивный режим (PASV) — библиотека jlaffaye/ftp
// по умолчанию работает через PASV для каналов данных.
func (c *Client) Connect(addr string) error {
	// Таймаут на подключение, чтобы не зависать на недоступных адресах.
	conn, err := ftp.Dial(addr, ftp.DialWithTimeout(10*time.Second))
	if err != nil {
		return fmt.Errorf("dial: %w", err)
	}
	c.conn = conn
	return nil
}

// Login выполняет авторизацию на сервере.
func (c *Client) Login(user, pass string) error {
	if c.conn == nil {
		return fmt.Errorf("not connected")
	}
	if err := c.conn.Login(user, pass); err != nil {
		return fmt.Errorf("login: %w", err)
	}
	return nil
}

// List возвращает список записей в текущем каталоге сервера.
func (c *Client) List() ([]*ftp.Entry, error) {
	if c.conn == nil {
		return nil, fmt.Errorf("not connected")
	}
	entries, err := c.conn.List("")
	if err != nil {
		return nil, fmt.Errorf("list: %w", err)
	}
	return entries, nil
}

// Get скачивает удалённый файл remote в локальный файл local.
func (c *Client) Get(remote, local string) error {
	if c.conn == nil {
		return fmt.Errorf("not connected")
	}

	resp, err := c.conn.Retr(remote)
	if err != nil {
		return fmt.Errorf("retr: %w", err)
	}
	defer resp.Close()

	f, err := os.Create(local)
	if err != nil {
		return fmt.Errorf("create local: %w", err)
	}
	defer f.Close()

	if _, err := io.Copy(f, resp); err != nil {
		return fmt.Errorf("copy: %w", err)
	}
	return nil
}

// Put загружает локальный файл local на сервер как remote.
func (c *Client) Put(local, remote string) error {
	if c.conn == nil {
		return fmt.Errorf("not connected")
	}

	f, err := os.Open(local)
	if err != nil {
		return fmt.Errorf("open local: %w", err)
	}
	defer f.Close()

	if err := c.conn.Stor(remote, f); err != nil {
		return fmt.Errorf("stor: %w", err)
	}
	return nil
}

// Quit закрывает соединение с сервером.
func (c *Client) Quit() error {
	if c.conn == nil {
		return nil
	}
	err := c.conn.Quit()
	c.conn = nil
	return err
}