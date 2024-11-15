package sprint;

public class AreaCalculator {
    public static double calculateArea(double x) {
        return Math.round(Math.sqrt(x));
    }

    public static double calculateArea(double x, double y) {
        return Math.round(x * y);
    }

    public static double calculateArea(double x, boolean isCircle) {
        if (isCircle) {
            return Math.round(Math.sqrt(x) * Math.PI);
        } else {

            return (0 * 0);
        }
    }
}
