package sprint;

public class AreaCalculator {
    public static double calculateArea(double x) {
        double Area = (x * x);
        return Math.round((Area * 100) / 100); 
    }

    public static double calculateArea(double x, double y) {
        double Area = (x * y);
        double result = Math.round(Area * 100) / 100;
        return result;
    }

    public static double calculateArea(double x, boolean isCircle) {
        if (isCircle) {
            double Area = ((x * x) * Math.PI);
            return Math.round((Area * 100) / 100);
        } else {

            return (0 * 0);
        }
    }
}
