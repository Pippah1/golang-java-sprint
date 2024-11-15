package sprint;

public class AreaCalculator {
    public double squareArea(int a) {
        return Math.round(a * a);
    }

    public double rectangleArea(int a, int b) {
        return Math.round(a * b);
    }

    public double circleArea(int r) {
        return Math.round((r * r) * Math.PI);
    }

}
