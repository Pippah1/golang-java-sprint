package sprint.JavaTasks;

public class BasicCalc {

  public int doOperation(int a, char op, int b) {
       if (op == '-') {
        return a - b;
       }
       if (op == '+') {
        return a + b;
       }
       if (op == '/' && b != 0) {
        return a / b;
       }
       if (op == '*' && b != 0) {
        return a * b;
       }
       if (op == '%' && b != 0) {
        return a % b;
       }
    
       else return 0;
  }

}