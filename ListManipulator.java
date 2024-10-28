package sprint;

import java.util.ArrayList;
import java.util.List;

public class ListManipulator {

    public List<String> manipulateList(List<String> list) {

        List<String> modList = new ArrayList<>();
        int listSize = modList.size();

        if (modList.isEmpty() == false) {
            modList.removeLast();
            modList.add("The size of the list is " + listSize);
            modList.add("last");
            modList.add(0, "first");
        }

        return modList;
    }

}

//       if (modList.isEmpty() == true) {
   // modList.add("first");
//}
