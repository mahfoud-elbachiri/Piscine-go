package piscine


func Atoi(s string) int {
   // start with Atoi


   pos := 0
   hold := 0
  if s == "" {
    return 0
  }


   if (s[0] == '-') || (s[0] == '+') {
       pos += 1
   }


   /*if s[0] == '-' && s[1] == '+' && len(s)>1  {
       pos += 1
   }*/


   for i := pos; i < len(s); i++ {
     
       if !(s[i] >= '0' && s[i] <= '9') {
           return 0
       }


       if s[0] == '-' {
           hold = hold*10 - int(s[i]-48)
       } else {
           hold = hold*10 + int(s[i]-48)
       }
     
   }

   return hold
}

