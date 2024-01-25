package piscine

func Max(a []int) int {
x := 0
  
  if a != nil {
  for i := 0; i <len(a);i++{
   
      if a[i] > x{
        x = a[i]
      } 
      
    }
  }


  return x

}
