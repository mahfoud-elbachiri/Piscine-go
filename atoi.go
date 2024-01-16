package piscine 
///import "fmt"

func Atoi(s string) int {

  pos := 0
   a := 0
  
  for i,_ := range s {
    if (s[i] == '-' || s[i] == '+'){
      pos++
    }
  } 
  
  for i := pos; i < len(s) ; i++ {
    
    if (s[i] < '0' || s[i] > '9'){
      return 0
      
    } else if (s[0] == '+' && s[1] != '+') || (s[0] >= '0' && s[0] <= '9') {
      a = a * 10 + int(s[i] - 48)
      
    } else if s[0] == '-' && s[1] != '-'{
        a = a * 10 - int(s[i] - 48)
    }
  }
  return a
}