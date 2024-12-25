package sprint.JavaTasks;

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


//public class ArrayAdder {
    //public static int[] concatArrays(int[] arr1, int[] arr2) {
        // Create a new array with a length equal to the sum of arr1 and arr2 lengths
        //int[] result = new int[arr1.length + arr2.length];
        
        // Copy elements of arr1 into result
        //for (int i = 0; i < arr1.length; i++) {
        //    result[i] = arr1[i];
        //}

        // Copy elements of arr2 into result after arr1's elements
        //for (int i = 0; i < arr2.length; i++) {
        //    result[arr1.length + i] = arr2[i];
        //}
        
        //return result;
    //}
//}