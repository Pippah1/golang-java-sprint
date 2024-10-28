package sprint;

public class ArrayAdder {
    public static int[] concatArrays(int[] arr1, int[] arr2) {
        int a1 = arr1.length;
        int a2 = arr2.length;

        int [] result = new int[a2 + a1];

        System.arraycopy(arr1, 0, result, 0, a1);
        System.arraycopy(arr2, 0, result, a1, a2);

        return result;
    }
}