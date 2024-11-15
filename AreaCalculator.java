package sprint;

public class AreaCalculator {
    public double squareArea(double a) {
        return Math.round(a * a);
    }

    public double rectangleArea(double a, double b) {
        return Math.round(a * b);
    }

    public double circleArea(double r, boolean check) {
        if (r > 0) {
            return Math.round((r * r) * Math.PI);
        }
        return (0.0 / 0.0);
    }

}
