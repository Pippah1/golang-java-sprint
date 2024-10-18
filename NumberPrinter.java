package sprint;

public class NumberPrinter {

    public String printNums(int a) {
        var result = "";
        if (a > 0) {
        for (var r = 0; r < a; r++) {
            result += r;
        }
        return result;
        }
        else return "Negative numbers are not allowed";
    }

}
