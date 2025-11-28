import re
import pandas as pd
import matplotlib.pyplot as plt
import sys

def parse_runtime_data(file_path):
    # Create a list to store all runtime values
    runtimes = []
    
    # Open the file and read line by line
    with open(file_path, 'r') as file:
        for line in file:
            # Extract the runtime using regular expression
            runtime_match = re.search(r'Runtime: (\d+)ms', line)
            
            if runtime_match:
                runtime = int(runtime_match.group(1))
                runtimes.append(runtime)
    
    # Convert the list of runtimes to a Pandas DataFrame
    df = pd.DataFrame(runtimes, columns=['Runtime'])
    return df

def create_box_plots(df1, df2):
    # Create a box plot for two datasets side by side
    plt.figure(figsize=(8, 6))
    
    # Create the boxplot with wider boxes and patch_artist to fill colors
    plt.boxplot([df1['Runtime'], df2['Runtime']], 
                vert=False, 
                labels=['With Certification', 'Without Certification'],
                widths=0.6,  # Increase the width of the boxes
                patch_artist=False)  # Enables box color fill
    
    # Customize the plot
    plt.title('Runtime of adding a point to a ledger')
    plt.xlabel('Runtime (ms)')

    # Add horizontal grid lines (dotted)
    plt.grid(True, which='both', axis='x', linestyle='--', color='gray')
    
    # Show the plot
    plt.show()

if __name__ == "__main__":
    # Check if the correct number of arguments is provided
    if len(sys.argv) != 3:
        print("Usage: python script_name.py <datasetWcerts.txt> <datasetWOcerts.txt>")
        sys.exit(1)

    # Get the file paths from command line arguments
    file_path1 = sys.argv[1]
    file_path2 = sys.argv[2]

    # Parse the datasets
    df1 = parse_runtime_data(file_path1)
    df2 = parse_runtime_data(file_path2)

    # Create box plots for both datasets
    create_box_plots(df1, df2)
 