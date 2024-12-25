package sprint.JavaTasks;

public class DigitSum {

    public static int sumOfDigits(int number) {
        int sum = 0;
        if (number < 0) {
            number = -number;
        }
        while (number > 0) {
            int digit = number % 10;
            sum = sum + digit;
            number = number / 10;
        }
        return sum;
    }

}
