package sprint;

import java.util.List;

public class ListManipulator {

    public List<String> manipulateList(List<String> list) {

        if (list.isEmpty()) {
            list.add("1");
        }

        else {
            
            list.removeLast();

            list.add("The size of the list is " + list.size());

            list.add("last");

            list.add(0, "first");
        }

        return list;
    }

}


