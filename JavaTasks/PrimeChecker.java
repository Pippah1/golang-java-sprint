package sprint.JavaTasks;

public class PrimeChecker {
    public static boolean isPrime(int number) {
        if (number <= 1) {
            return false;
        }

        if (number % 2 == 0) {
            return false;
        }
        return true;
    }
}
