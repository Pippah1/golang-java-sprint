package sprint;

public class DigitSum {

    public static int sumOfDigits(int number) {
        int sum = 0;
        while (number > 0) {
            int digit = number % 10;
            sum += digit;
            if (number <= 0) {
                break;
            }
        }
        return sum;
    }

}
