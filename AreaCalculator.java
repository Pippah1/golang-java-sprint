package sprint;

public class AreaCalculator {
    public static double calculateArea(double x) {
        
        return Math.round((x * x) * 100) / 100; 
    }

    public static double calculateArea(double x, double y) {
        double Area = (x * y);
        return Math.round(Area * 100) / 100;
    }

    public static double calculateArea(double x, boolean isCircle) {
        if (isCircle) {
            double Area = (Math.sqrt(x) * Math.PI);
            return Math.round(Area * 100) / 100;
        } else {

            return (0 * 0);
        }
    }
}
