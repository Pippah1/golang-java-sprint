package sprint;

public class NumberPrinter {

    public String printNums(int a) {
        if (a < 0) {
            return "Negative numbers are not allowed";
        }

        var result = "";

        for (var r = 0; r < a; r++) {
            result += r;
        }
        return result;
    }

}
