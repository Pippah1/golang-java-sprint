package sprint.JavaTasks;

import java.util.Arrays;
import java.util.Iterator;
import java.util.List;
import java.util.NoSuchElementException;

public class CustomIterator implements Iterator<Integer> {
    private List<Integer> numbers;
    private int index = 0;


    public CustomIterator(List<Integer> numbers) {
        this.numbers = numbers;
    }

public boolean hasNext() {
    return index < numbers.size();
}

public Integer next() {
    if (!hasNext()) {
        throw new NoSuchElementException();
    }
    return numbers.get(index++);
}

    public class Main {
        public static void main (String[] args) {
            List<Integer> numbers = Arrays.asList(1, 2, 3, 4, 5);
            CustomIterator iterator = new CustomIterator(numbers);
            while (iterator.hasNext()) {
            System.out.println(iterator.next());
        }
    }
    }
}
