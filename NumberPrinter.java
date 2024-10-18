package sprint;

public class NumberPrinter {

    public String printNums(int n) {
        var result = "";

        if (n >= 0) {
            for (int r = 0; r < n; r++) {
                result += r;
            }
        }
        if (n < 0) {
            result += "Negative numbers are not allowed";
        }
        return result;
    }
}
