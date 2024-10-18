package sprint;

public class NumberPrinter {

    public String printNums(int n) {
        String result = "";

        if (n >= 0) {
            for (int r = 0; r < n; r++) {
                result += r;
            }
        }
        if (n < 0) {
            result = "Negative numbers are not allowed";
        }
        return result;
    }
}
