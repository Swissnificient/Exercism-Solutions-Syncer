package cars

func CalculateWorkingCarsPerHour(productionRate int, successRate float64) float64 {
    workingCarsPerHour := float64(productionRate) * (successRate/100)
    return workingCarsPerHour
	
}

func CalculateWorkingCarsPerMinute(productionRate int, successRate float64) int {
   workingCarsPerHour := float64(productionRate) * (successRate/100)
    return int(workingCarsPerHour/60)
}

func CalculateCost(carsCount int) uint {
    var carsCost int
	costOfTen := 95000
    costofOne := 10000
    cars := carsCount/10
    cost := carsCount % 10
    
    	if carsCount >= 10 {
       		carsCost = ((cars*costOfTen)+(cost*costofOne))
    			} else {
        	carsCost = (carsCount * costofOne)
    	}
    
    return uint(carsCost)
    
    
}
