package sprint.JavaTasks;

public class SmallestDivisor {
    public int smallestDivisor(int number) {
        for (int i = 2; i*i <= number; i++) { 

        if (number % i == 0)
        {
            return i;
        }

    }

    return number;
    }
}
