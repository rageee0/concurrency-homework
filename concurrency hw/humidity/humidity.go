package humidity

import (
	"concur2/coordinate"
	"context"
	"fmt"
	"math/rand"
	"sync"
	"time"
)

func Humidity(ctx context.Context, wg *sync.WaitGroup, transferPoint chan<- int, n int, coordinates string) {
	defer wg.Done()

	for {
		select {
		case <-ctx.Done():
			fmt.Println("Работа датчика влажности завершена.")
			return
		default:
			fmt.Println("Начало работы датчика влажности..")
			time.Sleep(1 * time.Second)
			humidity := HumiditySensor()
			fmt.Printf("Влажность: %d%% (Координаты датчика: %s)\n", humidity, coordinates)
			transferPoint <- humidity
		}
	}
}

func HumidityPool(ctx context.Context, humiditySensorCount int) <-chan int {
	humidityTransferPoint := make(chan int)
	wg := &sync.WaitGroup{}
	for i := 1; i <= humiditySensorCount; i++ {
		wg.Add(1)
		go Humidity(ctx, wg, humidityTransferPoint, i, coordinate.SensorCoordinates(i))
	}
	go func() {
		wg.Wait()
		close(humidityTransferPoint)
	}()
	return humidityTransferPoint

}

func HumiditySensor() int {
	return rand.Intn(101)
}
