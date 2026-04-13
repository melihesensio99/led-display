package main

import (
	"context"
	"fmt"
	"os/signal"
	"syscall"
	"time"

	"github.com/goburrow/modbus"
)

const (
	plc1 = "10.10.251.168:502"
	plc2 = "10.10.251.173:502"

	led1 = "/dev/ttyUSB0"
	led2 = "/dev/ttyUSB1"
)

func main() {
	ctx, cancel := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer cancel()

	for {
		if err := ctx.Err(); err != nil {
			return
		}

		time.Sleep(1 * time.Second)

		t1, err := read(plc1)
		if err != nil {
			fmt.Println(err.Error())
		}
		if t1 == 0 {
			t1 = 1111
		}
		err = write(led1, t1)
		if err != nil {
			fmt.Println(err.Error())
		}

		t2, err := read(plc2)
		if err != nil {
			fmt.Println(err.Error())
		}
		if t2 == 0 {
			t2 = 2222
		}
		err = write(led2, t2)
		if err != nil {
			fmt.Println(err.Error())
		}

	}
}

func read(address string) (uint16, error) {
	handler := modbus.NewTCPClientHandler(address)
	handler.Timeout = 5 * time.Second
	handler.SlaveId = 1

	err := handler.Connect()
	if err != nil {
		return 0, fmt.Errorf("failed to connect to plc at %s: %w", address, err)
	}
	defer handler.Close()

	client := modbus.NewClient(handler)
	result, err := client.ReadHoldingRegisters(100, 1)
	if err != nil {
		return 0, fmt.Errorf("failed to read from plc at %s: %w", address, err)
	}

	if len(result) != 2 {
		return 0, fmt.Errorf("got unexpected result length from plc at %s: got %d, want 2", address, len(result))
	}

	temperature := uint16(result[0])<<8 | uint16(result[1])

	return temperature, nil
}

func write(address string, value uint16) error {
	handler := modbus.NewRTUClientHandler(address)
	handler.BaudRate = 9600
	handler.DataBits = 8
	handler.Parity = "N"
	handler.StopBits = 1
	handler.SlaveId = 1
	handler.Timeout = 5 * time.Second

	err := handler.Connect()
	if err != nil {
		return fmt.Errorf("failed to connect to led display at %s: %w", address, err)
	}
	defer handler.Close()

	client := modbus.NewClient(handler)
	_, err = client.WriteSingleRegister(0, value)
	if err != nil {
		return fmt.Errorf("failed to write to led display at %s: %w", address, err)
	}

	return nil
}
