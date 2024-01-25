package piscine

func Max(a []int) int {
x := 0
  
  for i := range a{
    for j :=1;j<len(a);j++{
      if a[j] >= a[i]{
        x = a[j]
      } 
      
    }
  }


  return x

}
