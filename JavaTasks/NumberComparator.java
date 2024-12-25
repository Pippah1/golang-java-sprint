package sprint.JavaTasks;

public class NumberComparator {

    public String whichIsGreater(int n, double f) {
        if (n > f) {
            return "Integer";
        }

        if (f > n) {
            return "Float";
        }

        return "Same";
    }

}
