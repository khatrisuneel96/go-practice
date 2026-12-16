package cars

// CalculateWorkingCarsPerHour calculates how many working cars are
// produced by the assembly line every hour.
func CalculateWorkingCarsPerHour(productionRate int, successRate float64) float64 {
	carPerc := successRate / 100
	return float64(productionRate) * carPerc
}

// CalculateWorkingCarsPerMinute calculates how many working cars are
// produced by the assembly line every minute.
func CalculateWorkingCarsPerMinute(productionRate int, successRate float64) int {
	return int(CalculateWorkingCarsPerHour(productionRate, successRate) / 60)
}

func CalculateCost(carsCount int) uint {
	costOfCar := 10000
	costOfLot := 95000
	mod := 10
	
	findIndividualCars := carsCount % mod
	findLot := (carsCount - findIndividualCars) / mod

	perCarCost := findIndividualCars * costOfCar
	perLotCost := findLot * costOfLot

	return uint(perLotCost + perCarCost)
}
