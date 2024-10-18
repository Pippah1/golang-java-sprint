package sprint;

public class BasicCalc {

  public int doOperation(int a, char op, int b) {
       if (op == '-') {
        return a - b;
       }
       if (op == '+') {
        return a + b;
       }
       if (op == '/') {
        return a / b;
       }
       if (op == '*') {
        return a * b;
       }
       if (op == '%') {
        return a % b;
       }
    
       else return 0;
  }

}