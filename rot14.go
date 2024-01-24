package piscine


func Rot14(s string) string {
  p := []rune(s)

  for i:=0 ; i<len(s); i++{
    if (p[i]>= 'a' && p[i] <= 'l' )|| (p[i]>= 'A' && p[i] <= 'L') {
      p[i] += 14
    } else if (p[i]>= 'm' && p[i] <= 'z') || (p[i]>= 'M' && p[i] <= 'Z'){
       p[i] -= 12
    } else{
      continue
    }
  }

  

  return string(p)

}