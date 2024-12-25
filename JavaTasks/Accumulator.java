package sprint.JavaTasks;

public class Accumulator {

    public int accumulate(int n) {

        int sum = 0;

        if (n <= 0) {
            return 0;
        }

        if (n > 0) {
            for (int r = 0; r <= n; r++) {
                sum += r;
            }
            
        }

        return sum;
    }

}
