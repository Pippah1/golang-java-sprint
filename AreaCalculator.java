package sprint;

public class AreaCalculator {
    public static double calculateArea(double x) {
        double Area = Math.sqrt(x);
        return Math.round(Area);
    }

    public static double calculateArea(double x, double y) {
        double Area = (x * y);
        return Math.round(Area);
    }

    public static double calculateArea(double x, boolean isCircle) {
        if (isCircle) {
            double Area = (Math.sqrt(x) * Math.PI);
            return Math.round(Area);
        } else {

            return (0 * 0);
        }
    }
}
