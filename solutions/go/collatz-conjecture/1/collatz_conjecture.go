package collatzconjecture

import "fmt"

func CollatzConjecture(n int) (int, error) {
    var steps int
    for n <= 0 {
        return 0, fmt.Errorf("error")
    }
    for n == 1 {
        return 0, nil
    }
    
	for n > 0 {
        if n % 2 == 0 {
            n = n/2
            steps++
        }else{
            n = (n*3)+1
            steps++
        }
        if n == 1 {
            break
        }
    }
    return steps, nil
}
