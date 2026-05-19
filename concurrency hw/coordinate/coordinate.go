package coordinate

import "fmt"

func SensorCoordinates(coordinates int) string {
	sc := map[int]string{
		1: "Москва (55.7558° N, 37.6173° E)",
		2: "Санкт-Петербург (59.9343° N, 30.3351° E)",
		3: "Новосибирск (55.0084° N, 82.9357° E)",
		4: "Екатеринбург (56.8389° N, 60.6057° E)",
		5: "Казань (55.8304° N, 49.0661° E)",
	}
	coordinateName, ok := sc[coordinates]
	if !ok {
		fmt.Printf("Координаты для датчика %d не найдены. Используются координаты по умолчанию.\n", coordinates)
		return "Координаты не найдены"
	}
	return coordinateName
}
