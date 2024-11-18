package sprint;

import java.util.ArrayList;
import java.util.List;

public class PrimeFinder {
    public static List<Integer> findPrimesUpTo(Integer limit) {
        List<Integer> Primes = new ArrayList<>();

        for (int i = 2; i <= limit; i++) {
            if (i % 1 == 0 && i % i == 0 || i % 2 != 0 || i % 3 != 0) {
                Primes.add(i);
            }
        }
        return Primes;
    }
}
