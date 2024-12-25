package sprint.JavaTasks;

public class Fibonacci {

    public int calculateFibonacci(int n) {
        if (n < 0) {
            return -1;
        }
        if (n == 1 || n == 0) {
            return n;
        }
        return calculateFibonacci(n - 1) + calculateFibonacci(n - 2);
    }

}
