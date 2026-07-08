package generate

import "strings"

func GenerateArt(banner []string, input []string) string {
	
	var result strings.Builder

	for _, line := range  input{
		
		for i := 0; i < 9; i++ {
			
			for _, letter := range line {
				
				if letter<32||letter>126 {
					continue
				}
				start:=(int(letter)-32)*9
				result.WriteString(banner[start+i])
			}
			result.WriteString("\n")
		}
	}
	return result.String()
}