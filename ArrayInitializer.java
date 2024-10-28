package sprint;

public class ArrayInitializer {
    public int[] fillArray(int max) {
        if (max < 1) {
            return new int[0];
        }

        int[] array = new int[max];

        for (int i = 1; i < max; i++) {
            array [i] = i;
        }

        return array;
    }
}
