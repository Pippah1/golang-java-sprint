package sprint;

public class GCDCalculator {

    public int gcd(int a, int b) {
        for (int i = 2; i*i <= a; i++) { 
            for (int j = 2; j*j <=b; j++) {

                if (a % i == 0 && b % j == 0 && a == b)
                {
                    return i;
                }
            }
        }
        return a;
    }
}
