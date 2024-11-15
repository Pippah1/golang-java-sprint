package sprint;

public class AreaCalculator {
    public static double calculateArea(double x) {
        double Area = (x * x);
        return (Area * 100) / 100; 
    }

    public static double calculateArea(double x, double y) {
        double Area = (x * y);
        double result = (Area * 100) / 100;
        return result;
    }

    public static double calculateArea(double x, boolean isCircle) {
        if (isCircle) {
            double Area = ((x * x) * Math.PI);
            return (Area * 100) / 100;
        } else {
            isCircle = false;
            return (0 * 0);
        }
    }
}
