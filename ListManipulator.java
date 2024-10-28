package sprint;

import java.util.List;

public class ListManipulator {

    public List<String> manipulateList(List<String> list) {

        if (!list.isEmpty()) {
            list.removeLast();
        }

        if (!list.isEmpty()) {
            list.set(list.size() - 1, "The size of the list is " + list.size());
        }

            list.add("last");

            list.add(0, "first");

        return list;
    }

}


