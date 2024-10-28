package sprint;

public class ArrayAdder {
    public static int[] concatArrays(int[] arr1, int[] arr2) {
        int a1 = arr1.length;
        int a2 = arr2.length;

        int [] concated = new int[a2 + a1];

        for (int i = 0; i < concated.length; i++) {
            concated [i] = i + 1;
        }

        return concated;
    }
}