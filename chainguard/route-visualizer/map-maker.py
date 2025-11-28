import pandas as pd
import folium
from datetime import datetime
import argparse
import os
import re

def parse_arguments():
    parser = argparse.ArgumentParser(description='Create a map from a CSV file with GPS data.')
    parser.add_argument('csv_file', type=str, help='Path to the input CSV file.')
    parser.add_argument('-o', '--output', type=str, default='map.html', help='Output HTML file for the map.')
    parser.add_argument('--remove-duplicates', action='store_true', help='Remove duplicate entries.')
    return parser.parse_args()

def read_csv(csv_file):
    try:
        df = pd.read_csv(
            csv_file,
            delimiter=',',  # Changed from ';' to ','
            quotechar='"',
            escapechar='\\',
            encoding='utf-8'
        )
        return df
    except Exception as e:
        print(f"Error reading CSV file: {e}")
        exit(1)

def parse_timestamp(timestamp_str):
    # Example format: "Jun 28, 2024 @ 13:59:38.831"
    try:
        return datetime.strptime(timestamp_str, '%b %d, %Y @ %H:%M:%S.%f')
    except ValueError as e:
        print(f"Timestamp parsing error: {e} for timestamp {timestamp_str}")
        return None

def extract_coordinates(position_str):
    try:
        # Extract the numbers using regex
        match = re.match(r'POINT\s*\(\s*([-\d.]+)\s+([-\d.]+)\s*\)', position_str)
        if not match:
            raise ValueError("Position string does not match 'POINT (x y)' format.")
        lon, lat = map(float, match.groups())
        return [lat, lon]  # Folium uses [latitude, longitude]
    except Exception as e:
        print(f"Error parsing position: {e} for position {position_str}")
        return None

def process_data(df, remove_duplicates=False):
    # Parse timestamps
    df['parsed_timestamp'] = df['timestamp'].apply(parse_timestamp)
    df = df.dropna(subset=['parsed_timestamp'])

    # Extract coordinates
    df['coords'] = df['position'].apply(extract_coordinates)
    df = df.dropna(subset=['coords'])

    if remove_duplicates:
        df = df.drop_duplicates()

    # Sort by timestamp
    df = df.sort_values('parsed_timestamp').reset_index(drop=True)

    # Assign sequence numbers
    df['sequence'] = df.index + 1  # Starts from 1

    return df

def create_map(df, output_file):
    if df.empty:
        print("No data available to plot.")
        return

    # Calculate the average location for initial map centering
    avg_lat = df['coords'].apply(lambda x: x[0]).mean()
    avg_lon = df['coords'].apply(lambda x: x[1]).mean()

    m = folium.Map(location=[avg_lat, avg_lon], zoom_start=15)

    # Add numbered pin-like markers using folium.DivIcon
    for idx, row in df.iterrows():
        popup_content = (
            f"Time: {row['parsed_timestamp']}"
            f"Country Code: {row['country_code']}"
            f"Route ID: {row['route_id']}"
        )
        folium.Marker(
            location=row['coords'],
            popup=folium.Popup(popup_content, parse_html=True),
            icon=folium.DivIcon(
                html=f"""
                <div style="
                    font-size: 12pt;
                    color: black;
                    background-color: white;
                    border-radius: 50%;
                    width: 24px;
                    height: 24px;
                    display: flex;
                    align-items: center;
                    justify-content: center;
                    border: 2px solid blue;
                ">
                    {row['sequence']}
                </div>
                """
            )
        ).add_to(m)

    # Draw lines between points
    folium.PolyLine(df['coords'].tolist(), color="blue", weight=1.7, opacity=0.5).add_to(m)

    # Optionally, add a start and end marker with different colors
    if not df.empty:
        # Start marker
        folium.Marker(
            location=df.iloc[0]['coords'],
            popup=folium.Popup("Start", parse_html=True),
            icon=folium.Icon(color='green', icon='play')
        ).add_to(m)
        
        # End marker
        folium.Marker(
            location=df.iloc[-1]['coords'],
            popup=folium.Popup("End", parse_html=True),
            icon=folium.Icon(color='red', icon='stop')
        ).add_to(m)

    # Save the map to an HTML file
    try:
        m.save(output_file)
        print(f"Map has been saved to {os.path.abspath(output_file)}")
    except Exception as e:
        print(f"Error saving map: {e}")

def main():
    args = parse_arguments()
    df = read_csv(args.csv_file)
    processed_df = process_data(df, remove_duplicates=args.remove_duplicates)
    create_map(processed_df, args.output)

if __name__ == "__main__":
    main()
