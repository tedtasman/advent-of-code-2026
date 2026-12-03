program Two;
uses sysutils;
var
    F:              file of char;
    Current:        char;
    Filename:       string;
    Pattern:        string;
    Moves:          integer;
    PatternLength:  integer;
    I:              integer;
    J:              integer;
    RCount:         integer;
    OCount:         integer;
    YCount:         integer;
    GCount:         integer;
    BCount:         integer;
    VCount:         integer;
    Rearranged:     ansistring;


function Move(i: integer): integer;

begin
    if (i = PatternLength) then
        Move := 1
    else
        Move := i + 1;
end;


begin
    Pattern := 'roygbv';
    PatternLength := Length(Pattern);
    Rearranged := '';
    RCount := 0;
    OCount := 0;
    YCount := 0;
    GCount := 0;
    BCount := 0;
    VCount := 0;

    writeln('Enter program file name: ');
    readln(Filename);
    
    assign(F, Filename);
    reset(F);
    read(F, Current);
    
    Moves := 0;
    I := 2; (*WHY does this need to start at 2??*)
    (*This is a terrible way to do this, but idk how to do a hashmap in pascal*)
    while not eof(F) do
    begin
        (*Advance to next program step*)
        if (Pattern[I] = Current) then
        begin
            (*Count letters*)
            if (Pattern[I] = 'r') then
                RCount := RCount + 1
            else if (Pattern[I] = 'o') then
                OCount := OCount + 1
            else if (Pattern[I] = 'y') then
                YCount := YCount + 1
            else if (Pattern[I] = 'g') then
                GCount := GCount + 1
            else if (Pattern[I] = 'b') then
                BCount := BCount + 1
            else if (Pattern[I] = 'v') then
                VCount := VCount + 1;

            read(F, Current);
        end;

        

        (*Record move, step pattern*)
        Moves := Moves + 1;
        I := Move(I);
    end;
    close(F);
    writeln('Moves: ', Moves);
    
    (*you may not like it but this is peak performance*)
    for i := 1 to RCount do appendstr(Rearranged, 'r');
    for i := 1 to VCount do appendstr(Rearranged, 'v');
    for i := 1 to BCount do appendstr(Rearranged, 'b');
    for i := 1 to GCount do appendstr(Rearranged, 'g');
    for i := 1 to YCount do appendstr(Rearranged, 'y');
    for i := 1 to OCount do appendstr(Rearranged, 'o');
    Moves := 0;
    I := 2; (*Again no clue why these are the initializations that work*)
    J := 1; (*Is Pascal 1-indexed?*)
    while (J <= Length(Rearranged)) do
    begin
        if (Pattern[I] = Rearranged[J]) then
        begin
            J := J + 1;
        end;

        Moves := Moves + 1;
        I := Move(I);
    end;
    writeln('Most moves: ', Moves);
end.

