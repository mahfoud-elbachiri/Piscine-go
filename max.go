package piscine

func Max(a []int) int {
x := 0
  
  if a != nil {
  for i := 0; i <len(a);i++{
    for j :=1;j<len(a);j++{
      if a[j] > a[i]{
        x = a[j]
      } 
      
    }
  }} else {
    return 0
  }


  return x

}
