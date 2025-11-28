import re
import sys

def calculate_average_runtime(file_path):
    total_runtime = 0
    count = 0
    max_runtime = 0
    min_runtime = 9999999999 
    
    # Open the file and read line by line
    with open(file_path, 'r') as file:
        for line in file:
            # Extract the runtime using regular expression
            match = re.search(r'Runtime: (\d+)ms', line)
            if match:
                runtime = int(match.group(1))
                total_runtime += runtime
                count += 1

                if runtime > max_runtime: 
                    max_runtime = runtime 
                if runtime < min_runtime: 
                    min_runtime = runtime

    # Calculate average if there are any entries
    if count > 0:
        average_runtime = total_runtime / count
        print(f"Total Runtime: {total_runtime:.2f} ms")
        print(f"Average Runtime: {average_runtime:.2f} ms")
        print(f"Max Runtime: {max_runtime:.2f} ms")
        print(f"Min Runtime: {min_runtime:.2f} ms")
    else:
        print("No runtime entries found.")


# Ensure the script receives the filename as an argument
if len(sys.argv) != 2:
    print("Usage: python calculate_average_runtime.py <file_path>")
    sys.exit(1)

# Get the file path from command line argument
file_path = sys.argv[1]

calculate_average_runtime(file_path)
