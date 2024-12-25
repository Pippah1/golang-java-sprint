package sprint.JavaTasks;

public class PowerCalculator {
    public int calculatePower(int base, int exponent) {

        int powerNum = 0;

        if (exponent == 0) {
            return 1;
        }

        if (exponent == 1) {
            return base;
        }

        powerNum += Math.pow(base, exponent);
        return powerNum;
    }
}