package sprint;

public class NumberPrinter {

    public String printNums(int a) {
        var result = "";

        if (a > 0) {
        for (var r = 0; r < a; r++) {
            result += r;
        }

        }
        if (a < 0) {
            result += "Negative numbers are not allowed";
        }
        return result;
    }
}
