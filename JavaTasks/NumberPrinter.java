package sprint.JavaTasks;

public class NumberPrinter {

    public void printNums(int n) {

        if (n >= 0) {
            for (int r = 0; r <= n; r++) {
                System.out.println(r);
            }
        }
        if (n < 0) {
            System.out.println("Negative numbers are not allowed");
        }
    }
}
