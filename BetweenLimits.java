package sprint;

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

      for (var r = start + 1; r < end; r++) {
		
		result += r;
	}
    return result;
  }

}
