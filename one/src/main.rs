use std::{collections::HashMap, f32::INFINITY};




fn load_ids(file_path: &String) -> Result<Vec<i32>, std::io::Error> {
    let contents = std::fs::read_to_string(file_path)?;
    Ok(contents.lines().map(|id| {id.parse::<i32>().unwrap()}).collect())
}

fn multi_mode(ids: Vec<i32>, num_modes: usize) -> Vec<i32> {
    let mut id_map: HashMap<i32, i32> = HashMap::new();
    let mut modes: Vec<i32> = Vec::new();

    ids.iter().for_each(|id| {
        let lowest_mode = modes.get(0).unwrap_or(&-1);
        let lowest_count = *id_map.get(lowest_mode).unwrap_or(&-1);
        let count = id_map.entry(*id).or_insert(0);
        *count += 1;
        
        // println!("ID: {}, count: {}", id, count);

        // println!("Lowest mode: {} with {} occurrences", lowest_mode, lowest_count);

        if modes.len() < num_modes && !modes.contains(id) {
            modes.push(*id);
            println!("Added {}, count {}", id, count);
        }

        // if mode found
        if *count > lowest_count || modes.len() < num_modes  {
            // if is new
            if !modes.contains(id) {
                modes[0] = *id
            }
            modes.sort_by(|a, b| id_map[a].cmp(&id_map[b]));
            println!("modes: {:?}", modes)
        }
    });
    println!("{:?}", id_map);
    modes
}

fn multi_mode_low(ids: Vec<i32>, num_modes: usize) -> Vec<i32> {
    let mut id_map: HashMap<i32, i32> = HashMap::new();
    let mut modes: Vec<i32> = Vec::new();

    ids.iter().for_each(|id| {
        let highest_mode = modes.get(0).unwrap_or(&-1);
        let highest_count = *id_map.get(highest_mode).unwrap_or(&(ids.len() as i32));
        let count = id_map.entry(*id).or_insert(0);
        *count += 1;
        
        println!("\nID: {}, count: {}", id, count);

        // println!("Lowest mode: {} with {} occurrences", highest_mode, highest_count);

        if modes.len() < num_modes && !modes.contains(id) {
            modes.push(*id);
            // println!("Added {}, count {}", id, count);
        }

        // if mode found
        if *count > highest_count || modes.len() < num_modes  {
            // if is new
            if !modes.contains(id) {
                modes[0] = *id;
            }
            modes.sort_by(|a, b| id_map[b].cmp(&id_map[a]));
            println!("Resorted")
        }

        println!("modes: {:?}", modes);
        println!("       {:?}", modes.iter().map(|m| id_map[m]).collect::<Vec<i32>>())
    });
    println!("{:?}", id_map);
    modes
}

fn main() {
    let args: Vec<String> = std::env::args().collect();
    if args.len() != 2 {
        println!("Expected 1 arg (file_path), got {}", args.len() - 1);
        return;
    }
    println!("{}", &args[1]);
    let ids = match load_ids(&args[1]) {
        Ok(ids) => ids,
        Err(error) => {println!("Failed to read file: {}", error); return;}
    };
    multi_mode_low(ids, 3).iter().for_each(|mode| println!("{}", mode));
}
