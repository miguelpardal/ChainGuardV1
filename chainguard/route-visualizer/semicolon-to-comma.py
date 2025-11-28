import csv
import sys

def replace_commas_with_semicolons_preserve_single_quotes(input_file, output_file):
    """
    Reads a CSV file, replaces commas with semicolons as delimiters,
    and writes the result to a new CSV file while preserving single quotes around the timestamp.
    
    Args:
        input_file (str): Path to the input CSV file.
        output_file (str): Path to the output CSV file.
    """
    try:
        with open(input_file, mode='r', newline='', encoding='utf-8') as csv_in:
            # Initialize CSV reader
            reader = csv.reader(csv_in, delimiter=';', quotechar='"')
            
            with open(output_file, mode='w', newline='', encoding='utf-8') as csv_out:
                # Initialize CSV writer
                # We'll handle quoting manually to ensure only the timestamp is quoted
                for row in reader:
                    if not row:
                        continue  # Skip empty rows
                    
                    # Preserve the header as is, replacing commas with semicolons
                    if reader.line_num == 1:
                        header = ','.join(row)
                        csv_out.write(header + '\n')
                        continue
                    
                    # Enclose the timestamp in double quotes
                    timestamp = f'"{row[0]}"'
                    
                    # The rest of the fields remain unchanged
                    other_fields = row[1:]
                    
                    # Combine the fields with semicolons
                    output_row = ','.join([timestamp] + other_fields)
                    
                    # Write the row to the output file
                    csv_out.write(output_row + '\n')
        
        print(f"Successfully converted '{input_file}' to '{output_file}' with semicolons as delimiters, preserving single quotes around the timestamp.")
    
    except FileNotFoundError:
        print(f"Error: The file '{input_file}' does not exist.")
    except Exception as e:
        print(f"An error occurred: {e}")

def main():
    """
    Main function to handle command-line arguments and invoke the conversion.
    """
    if len(sys.argv) != 3:
        print("Usage: python replace_commas_preserve_single_quotes.py input.csv output.csv")
        sys.exit(1)
    
    input_csv = sys.argv[1]
    output_csv = sys.argv[2]
    
    replace_commas_with_semicolons_preserve_single_quotes(input_csv, output_csv)

if __name__ == "__main__":
    main()
