package seismicactivity

import (
	"concur2/coordinate"
	"context"
	"fmt"
	"math/rand"
	"sync"
	"time"
)

func SeismicActivity(ctx context.Context, wg *sync.WaitGroup, transferPoint chan<- int, n int, coordinates string) {
	defer wg.Done()

	for {
		select {
		case <-ctx.Done():
			fmt.Println("Работа датчика сейсмической активности завершена.")
			return
		default:
			fmt.Println("Начало работы датчика сейсмической активности..")
			time.Sleep(1 * time.Second)
			seismicActivity := Seismometer()
			fmt.Printf("Сейсмическая активность: %d баллов (Координаты датчика: %s)\n", seismicActivity, coordinates)
			transferPoint <- seismicActivity
		}
	}
}

func SeismicActivityPool(ctx context.Context, seismicSensorCount int) <-chan int {
	seismicTransferPoint := make(chan int)
	wg := &sync.WaitGroup{}
	for i := 1; i <= seismicSensorCount; i++ {
		wg.Add(1)
		go SeismicActivity(ctx, wg, seismicTransferPoint, i, coordinate.SensorCoordinates(i))
	}

	go func() {
		wg.Wait()
		close(seismicTransferPoint)
	}()
	return seismicTransferPoint
}

func Seismometer() int {
	return rand.Intn(13)
}
