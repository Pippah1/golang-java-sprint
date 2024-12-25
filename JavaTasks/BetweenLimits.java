package sprint.JavaTasks;

public class BetweenLimits {

  public String findRange(char from, char to) {
      if (from == to) {
        return "";
      }

      var start = from;
      var end = to;

      if (from > to) {
        start = to;
        end = from;
      }

      var result = "";

      start++;

      for (char r = start; r < end; r++) {
		
		result += r;
	}
    return result;
  }

}
